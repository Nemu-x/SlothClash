# Privacy policy

Sloth Clash has no accounts, analytics, telemetry, advertising or crash reporting. The project runs no server that collects data about you. Profiles, settings and logs stay on your computer.

The app does make network requests, listed below. Any server it contacts sees the IP address the request comes from.

## Requests the app makes

| When | Contacted | What is sent | How to stop it |
| --- | --- | --- | --- |
| You add a subscription, and on every refresh (automatic by default) | The subscription URL you entered | App and core version, operating system and its version, device model, a hardware ID (`x-hwid`), and `X-Client-Fingerprint-Policy: modern` when **TLS fingerprint** in **Settings** is Modern (the default) | Hardware ID: **Advanced → Device identity → Send HWID with subscription requests**. Automatic refresh: the profile's auto-update setting. Fingerprint policy: choose Compatibility. The other fields are always sent |
| You connect with a profile whose rules or DNS settings use geo databases and they are not on your computer yet; later about once a month, or when you press **Update geo data** | The address in the profile (`geox-url`), then GitHub (`MetaCubeX/meta-rules-dat`), then the jsDelivr CDN | A plain file download | Use a profile without geo rules, or put the files into the profile's runtime folder yourself |
| While connected: after connecting, and about every 45 seconds while the Home screen is open | `api.ipify.org` | A request through the active connection, to learn your exit IP. In Rule mode also a direct request, which can reveal your real IP | Turn off **Show exit IP and country flags** in **Settings**, or untick it in the Windows installer |
| Together with the check above | `ipwho.is` | The exit IP and, in Rule mode, the directly detected IP, to look up the country and city. This request does not use the app's proxy port, so in Proxy mode it can reveal your real IP | Turn off **Show exit IP and country flags** in **Settings**, or untick it in the Windows installer |
| When a country flag is shown | `flagcdn.com` | The country code, as part of the image address | Turn off **Show exit IP and country flags** in **Settings**, or untick it in the Windows installer |
| Background update check (on by default), and when you install an update | GitHub (`api.github.com` and release downloads) | The app version | Turn off **Automatic updates** in **Settings**. Manual checks still contact GitHub |
| Latency and availability checks | The test address, for example `cp.cloudflare.com`, `www.gstatic.com` or one set by your profile | A plain web request, normally through the tested proxy | Depends on your profile |
| Desync is enabled (off by default) | The selected services (YouTube, Discord) and the sites in your rules | Test requests without any account data | Turn off Desync |
| You enable the corporate VPN feature | GitHub, then your VPN gateway | A component download, then whatever your gateway requires to sign in | Do not enable the feature |

The hardware ID is a SHA-256 hash of a machine identifier. It is the same for every subscription on that computer, so providers can use it to recognise the device. It is sent by default because many providers require it.

## Your traffic and DNS

Once connected, your traffic is routed by the profile you chose. The proxy servers in it are run by your provider, not by this project, and the provider's own privacy policy applies.

DNS queries go to the resolvers set in your profile. If it sets none, the app uses public resolvers such as Cloudflare (`1.1.1.1`) and Google (`8.8.8.8`). A profile can also make the core download rule lists or geo databases from addresses it specifies.

## Windows installer

If they are missing, the installer downloads the Microsoft Visual C++ runtime and the Microsoft Edge WebView2 runtime from Microsoft. The app's interface runs in WebView2, which is covered by the [Microsoft privacy statement](https://privacy.microsoft.com/privacystatement).

## Third-party services

Privacy information for the services named above: [ipify](https://www.ipify.org/), [ipwho.is](https://ipwhois.io/), [Flagpedia / flagcdn](https://flagpedia.net/), [GitHub](https://docs.github.com/site-policy/privacy-policies/github-general-privacy-statement), [jsDelivr](https://www.jsdelivr.com/terms/privacy-policy-jsdelivr-net), [Cloudflare](https://www.cloudflare.com/privacypolicy/), [Google](https://policies.google.com/privacy).

## Removing your data

On Windows, select **Remove user data** in the uninstaller. It deletes the profiles, runtime files and logs.

## Questions

Open an [issue](https://github.com/Nemu-x/SlothClash/issues). Please do not include subscription links or other secrets.
