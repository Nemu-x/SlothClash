package realitylab

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// transportInbound is one way into an Xray server, and what the proxy in the
// core needs to use it.
type transportInbound struct {
	name   string
	stream map[string]any // Xray streamSettings
	vision bool
	proxy  map[string]any
}

// TestFingerprintTransports probes what the REALITY matrix leaves out, under
// both values of client-fingerprint-policy (0047) and with stock mihomo for
// comparison: REALITY over gRPC and XHTTP, VLESS without TLS (the policy must
// not touch it) and VLESS over ordinary TLS.
func TestFingerprintTransports(t *testing.T) {
	if os.Getenv("XRAY_LAB") != "1" {
		t.Skip("set XRAY_LAB=1 (needs Docker + internet) to run the REALITY lab")
	}
	patched, stock := os.Getenv("SLOTH_MIHOMO_BIN"), os.Getenv("SLOTH_MIHOMO_STOCK_BIN")
	if patched == "" {
		t.Skip("set SLOTH_MIHOMO_BIN (patched core)")
	}
	certPEM, keyPEM := selfSigned(t)
	realityOpts := map[string]any{"public-key": labPublicKey, "short-id": labShortID}
	reality := func(network, key string, settings map[string]any) map[string]any {
		s := map[string]any{"network": network, "security": "reality", "realitySettings": map[string]any{
			"show": false, "dest": labSNI + ":443", "xver": 0, "serverNames": []string{labSNI},
			"privateKey": labPrivateKey, "shortIds": []string{labShortID},
		}}
		if key != "" {
			s[key] = settings
		}
		return s
	}
	inbounds := func(version string) []transportInbound {
		xhttp := map[string]any{"path": "/xh", "mode": "auto"}
		if cmpVersion(version, "25.1.30") < 0 {
			xhttp["xPaddingBytes"] = "0-1000" // see startXHTTPServers
		}
		return []transportInbound{
			{name: "reality-grpc", stream: reality("grpc", "grpcSettings", map[string]any{"serviceName": "lab"}), proxy: map[string]any{
				"tls": true, "servername": labSNI, "network": "grpc", "grpc-opts": map[string]any{"grpc-service-name": "lab"}, "reality-opts": realityOpts}},
			{name: "reality-xhttp", stream: reality("xhttp", "xhttpSettings", xhttp), proxy: map[string]any{
				"tls": true, "servername": labSNI, "alpn": []string{"h2"}, "network": "xhttp",
				"xhttp-opts": map[string]any{"path": "/xh", "mode": "stream-one"}, "reality-opts": realityOpts}},
			{name: "no-tls", stream: map[string]any{"network": "tcp", "security": "none"}, proxy: map[string]any{"network": "tcp"}},
			{name: "tls", vision: true, stream: map[string]any{"network": "tcp", "security": "tls", "tlsSettings": map[string]any{
				"certificates": []any{map[string]any{"certificate": strings.Split(strings.TrimSpace(certPEM), "\n"), "key": strings.Split(strings.TrimSpace(keyPEM), "\n")}},
			}}, proxy: map[string]any{"network": "tcp", "tls": true, "servername": "lab.test", "skip-cert-verify": true, "flow": "xtls-rprx-vision"}},
		}
	}

	var rows []row
	extra := map[*server]map[string]any{}
	for _, version := range []string{"24.12.31", "26.4.13", "26.11.9"} {
		for _, in := range inbounds(version) {
			s := startTransportServer(t, version, in)
			extra[s] = in.proxy
			for _, fp := range []string{"", "auto", "chrome", "firefox"} {
				rows = append(rows, row{srv: s, fingerprint: fp})
			}
		}
	}

	type scenario struct {
		name, bin, policy string
	}
	scenarios := []scenario{{"modern", patched, "modern"}, {"compatibility", patched, "compatibility"}}
	if stock != "" {
		scenarios = append(scenarios, scenario{"stock", stock, ""})
	}
	for si, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			keys := map[string]any{}
			if sc.policy != "" {
				keys["client-fingerprint-policy"] = sc.policy
			}
			ports, coreLog := startCoreProxies(t, sc.bin, keys, rows, listenerPortBase+(30+si)*listenerPortStride, func(r row) map[string]any { return extra[r.srv] })
			for i, r := range rows {
				ok, detail := probe(ports[i], 3)
				t.Logf("%-40s ok=%v", r.name(), ok)
				if sc.bin == stock {
					continue // for comparison only: the matrix models stock
				}
				if ok {
					continue
				}
				// As in the matrix, a failure counts only if it reproduces.
				again, againDetail := probe(ports[i], 3)
				if again {
					t.Logf("flaky %s: first round [%s]", r.name(), detail)
					continue
				}
				t.Errorf("%s: round 1 [%s], round 2 [%s]", r.name(), detail, againDetail)
				if b, err := os.ReadFile(coreLog); err == nil {
					t.Logf("core log for p%d:\n%s", i, grepLines(string(b), fmt.Sprintf(" p%d ", i)))
				}
			}
		})
	}
}

func startTransportServer(t *testing.T, version string, in transportInbound) *server {
	t.Helper()
	client := map[string]any{"id": labUUID}
	if in.vision {
		client["flow"] = "xtls-rprx-vision"
	}
	cfg := map[string]any{
		"log": map[string]any{"loglevel": "info"},
		"dns": map[string]any{"servers": []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"}, "queryStrategy": "UseIPv4"},
		"inbounds": []any{map[string]any{
			"listen": "0.0.0.0", "port": innerPort, "protocol": "vless",
			"settings":       map[string]any{"clients": []any{client}, "decryption": "none"},
			"streamSettings": in.stream,
		}},
		"outbounds": []any{map[string]any{"protocol": "freedom", "settings": map[string]any{"domainStrategy": "UseIPv4"}}},
	}
	dir := t.TempDir()
	writeJSON(t, filepath.Join(dir, "config.json"), cfg)
	name := fmt.Sprintf("sloth-xlab-%s-%s-%s", strconv.FormatInt(time.Now().UnixNano()%1e8, 36), version, in.name)
	out, err := exec.Command("docker", "run", "-d", "--name", name, "-p", fmt.Sprintf("127.0.0.1::%d", innerPort),
		"-v", filepath.ToSlash(dir)+":/etc/xray:ro", xrayImage(t, version)).CombinedOutput()
	if err != nil {
		t.Fatalf("docker run %s: %v\n%s", name, err, out)
	}
	t.Cleanup(func() {
		if t.Failed() {
			if out, err := exec.Command("docker", "logs", "--tail", "40", name).CombinedOutput(); err == nil {
				t.Logf("server log %s:\n%s", name, out)
			}
		}
		_ = exec.Command("docker", "rm", "-f", name).Run()
	})
	out, err = exec.Command("docker", "port", name, fmt.Sprintf("%d/tcp", innerPort)).Output()
	if err != nil {
		t.Fatalf("docker port %s: %v", name, err)
	}
	_, portStr, err := net.SplitHostPort(strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0]))
	if err != nil {
		t.Fatalf("docker port %s: %q", name, out)
	}
	port, _ := strconv.Atoi(portStr)
	waitTCP(t, port, 30*time.Second)
	return &server{version: version, variant: in.name, port: port, container: name}
}

// selfSigned returns a throwaway certificate for lab.test and its key.
func selfSigned(t *testing.T) (string, string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "lab.test"}, DNSNames: []string{"lab.test"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})),
		string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}))
}
