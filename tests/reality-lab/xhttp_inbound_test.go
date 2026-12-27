package realitylab

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestXrayClientXHTTPInbound runs Xray clients against the VLESS-REALITY-XHTTP
// inbound of the patched core, in every mode: several transfers at once, each
// checked by its SHA-256. Core patch 0064 refuses a second download of one
// session, which a real client must never run into.
func TestXrayClientXHTTPInbound(t *testing.T) {
	if os.Getenv("XRAY_LAB") != "1" {
		t.Skip("set XRAY_LAB=1 (needs Docker + internet) to run the REALITY lab")
	}
	bin := os.Getenv("SLOTH_MIHOMO_BIN")
	if bin == "" {
		t.Skip("set SLOTH_MIHOMO_BIN")
	}
	modes := []string{"packet-up", "stream-up", "stream-one"}
	ports := startXHTTPInbounds(t, bin, modes)
	target := fmt.Sprintf("http://127.0.0.1:%d/sum", startSumServer(t))

	for _, version := range []string{"25.7.25", "26.11.9"} {
		for i, mode := range modes {
			t.Run(version+"-"+mode, func(t *testing.T) {
				port, container := startXrayXHTTPClient(t, version, mode, ports[i])
				// the first connection to a fresh REALITY server may be slow
				if _, err := uploadSum(port, target, 64<<10); err != nil {
					t.Logf("warm-up: %v", err)
				}
				var wg sync.WaitGroup
				for n := 0; n < 8; n++ {
					wg.Add(1)
					go func() {
						defer wg.Done()
						for r := 0; r < 3; r++ {
							if _, err := uploadSum(port, target, 4<<20); err != nil {
								t.Errorf("transfer: %v", err)
								return
							}
						}
					}()
				}
				wg.Wait()
				if t.Failed() {
					if out, err := exec.Command("docker", "logs", "--tail", "60", container).CombinedOutput(); err == nil {
						t.Logf("Xray client log:\n%s", out)
					}
				}
			})
		}
	}
}

// startXHTTPInbounds runs the core with one VLESS-REALITY-XHTTP listener per
// mode on every interface, so the containers reach them.
func startXHTTPInbounds(t *testing.T, bin string, modes []string) []int {
	t.Helper()
	home := t.TempDir()
	ports := reservePorts(t, listenerPortBase+24*listenerPortStride, len(modes))
	var listeners []any
	for i, mode := range modes {
		listeners = append(listeners, map[string]any{
			"name": "in-" + mode, "type": "vless", "listen": "0.0.0.0", "port": ports[i],
			"users":        []any{map[string]any{"username": "lab", "uuid": labUUID}},
			"xhttp-config": map[string]any{"path": "/xh", "mode": mode},
			"reality-config": map[string]any{
				"dest": labSNI + ":443", "private-key": labPrivateKey,
				"short-id": []string{labShortID}, "server-names": []string{labSNI},
			},
		})
	}
	writeJSON(t, filepath.Join(home, "config.yaml"), map[string]any{
		"mixed-port": 0, "log-level": "info", "mode": "rule", "ipv6": false,
		"listeners": listeners, "rules": []string{"MATCH,DIRECT"},
	})
	logf, err := os.Create(filepath.Join(home, "core.log"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, bin, "-d", home)
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatalf("start %s: %v", bin, err)
	}
	t.Cleanup(func() {
		cancel()
		_ = cmd.Wait()
		_ = logf.Close()
		if t.Failed() {
			if b, err := os.ReadFile(logf.Name()); err == nil {
				t.Logf("core log:\n%s", b)
			}
		}
	})
	for _, p := range ports {
		waitTCP(t, p, 20*time.Second)
	}
	return ports
}

// startXrayXHTTPClient runs an Xray client with an HTTP proxy inbound and the
// core's listener on the host as its server.
func startXrayXHTTPClient(t *testing.T, version, mode string, serverPort int) (int, string) {
	t.Helper()
	cdir := t.TempDir()
	writeJSON(t, filepath.Join(cdir, "config.json"), map[string]any{
		"log": map[string]any{"loglevel": "warning"},
		"inbounds": []any{map[string]any{
			"listen": "0.0.0.0", "port": innerPort, "protocol": "http", "settings": map[string]any{},
		}},
		"outbounds": []any{map[string]any{
			"protocol": "vless",
			"settings": map[string]any{"vnext": []any{map[string]any{
				"address": "host.docker.internal", "port": serverPort,
				"users": []any{map[string]any{"id": labUUID, "encryption": "none"}},
			}}},
			"streamSettings": map[string]any{
				"network": "xhttp", "xhttpSettings": map[string]any{"path": "/xh", "mode": mode},
				"security": "reality", "realitySettings": map[string]any{
					"serverName": labSNI, "fingerprint": "chrome", "publicKey": labPublicKey, "shortId": labShortID,
				},
			},
		}},
	})
	name := fmt.Sprintf("sloth-xlab-%s-%s-client-%s", strconv.FormatInt(time.Now().UnixNano()%1e8, 36), version, mode)
	out, err := exec.Command("docker", "run", "-d", "--name", name,
		"--add-host", "host.docker.internal:host-gateway",
		"-p", fmt.Sprintf("127.0.0.1::%d", innerPort),
		"-v", filepath.ToSlash(cdir)+":/etc/xray:ro", xrayImage(t, version)).CombinedOutput()
	if err != nil {
		t.Fatalf("docker run %s: %v\n%s", name, err, out)
	}
	t.Cleanup(func() { _ = exec.Command("docker", "rm", "-f", name).Run() })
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
	return port, name
}
