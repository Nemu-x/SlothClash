## Sloth Clash desktop `1.1.0` — 2026-12-29

> ℹ️ **You may be asked once to reinstall the helper service** after this update: the core changed. On Windows the installer handles it; on macOS and Linux click the banner and accept the prompt.

### English

**🎯 Desync picks strategies by what really works**
- The automatic search checks more than the page: for YouTube also the player and a video server, for Discord also the gateway and files from its CDN. It sends the same handshake as a browser, and prefers strategies that also pass with a small one, as other programs send.
- New strategies for networks where the page opened but videos did not play.
- A network that is down, a core that reloads or a full queue of decoys no longer counts against a strategy that works.
- After this update the search runs once more on every network: results are kept per core build.
- Desync library 0.3.1. Linux: a decoy that reached the server no longer breaks the connection, the core connects once more.

**🛰️ Mihomo core updated to `v1.19.36`**
- All Sloth Clash core changes carry over.

**🦊 Modern browser fingerprints**
- `chrome` and `auto` now send Chrome 155, `firefox` sends Firefox 160. The TLS fingerprint card in Settings switches back to the older ones (Compatibility). Names with a version are never changed. In Modern mode the app tells your subscription provider so with a request header.

**🔎 Failed connections**
- The Connections screen has a new tab with the connections that did not succeed. They are kept in memory only.

**🗺️ Smaller installers**
- Geo databases are no longer inside the installer. The app downloads the ones your profile needs on the first connection, so that connection needs access to the download address.

**🔧 For profile authors**
- `fallback-urls` for HTTP proxy and rule providers: the next address is tried also when an answer is a web page, is broken or has nothing usable in it. An address on another host never gets the tokens of the main one, so a mirror that needs a token has to carry it in its own address.
- `tun.udp-session-limit` (4096 by default) keeps programs with thousands of UDP sockets from using up the ports of the system.
- Sudoku v2 with the HTTP mask over plain HTTP no longer loses connections now and then.
- Health checks accept `min-bytes` and `stall`, and then read a body instead of headers only.
- `finalmask`: stricter checks of the settings, port lists in `udphop`, separate length and delay per piece in `fragment`.

**⚠️ What behaves differently**
- `support-x25519mlkem768: false` now means never. A node with this line no longer connects to servers that require the hybrid key exchange; remove the line to let the core choose.
- The compact `xdns` spelling is an error: it could not carry a connection. The profile still loads, the node does not connect, and the core log shows the current spelling.
- `xmc` works with Xray up to 26.11.9: later versions changed its format.

**🔒 Privacy**
- Download errors no longer show the subscription address.
- Redirects of a provider to another site no longer carry the subscription address or its tokens.

**🩹 Connection fixes**
- After a network change, for example from Wi-Fi to a cable, the servers of `nameserver-policy` and `proxy-server-nameserver-policy` no longer hang on connections of the old network.
- XHTTP packet-up: when a part of the upload is lost on the way, the connection now ends after 30 seconds without data instead of hanging.
- VLESS Encryption with 0-RTT on macOS and Linux: the first connections after the computer wakes up no longer fail because of an expired ticket.
- A DNS query over plain UDP that got lost is sent again after a second instead of failing after five.
- Proxy groups: a connection the app itself canceled no longer counts against the server, and one outage starts one check of the group.
- XHTTP uses less memory: closed connections are released at once.
- XHTTP: the end of an upload no longer gets lost when the connection closes right after it.
- `mux.cool`: a paused download or a closed connection no longer holds up the others, and new connections skip a link that stopped answering.

**📌 Known limitations**
- Windows on ARM64: the app is native, the core inside it is the x64 build and runs through the x64 emulation of Windows 11, as in 1.0.0.
- Windows: Desync strategies with a TCP decoy fail now and then, the cause is not known yet ([#178](https://github.com/Nemu-x/SlothClash/issues/178)).

### Русский

**🎯 Desync выбирает стратегию по тому, что действительно работает**
- Автоподбор проверяет не только страницу: у YouTube ещё плеер и видеосервер, у Discord ещё gateway и файлы с CDN. Он отправляет такое же рукопожатие, как браузер, и предпочитает стратегии, которые проходят и с маленьким рукопожатием, как у других программ.
- Новые стратегии для сетей, где страница открывалась, а видео не играло.
- Пропавшая сеть, перезагрузка ядра или полная очередь приманок больше не засчитываются как провал рабочей стратегии.
- После этого обновления подбор пройдёт заново в каждой сети: результаты хранятся для конкретной сборки ядра.
- Библиотека Desync 0.3.1. Linux: приманка, дошедшая до сервера, больше не обрывает соединение, ядро подключается ещё один раз.

**🛰️ Ядро mihomo обновлено до `v1.19.36`**
- Все изменения ядра Sloth Clash перенесены.

**🦊 Современные отпечатки браузеров**
- `chrome` и `auto` теперь отправляют Chrome 155, `firefox` — Firefox 160. Вернуть прежние можно в Настройках, на карточке отпечатка TLS (режим совместимости). Имена с версией не меняются никогда. В современном режиме приложение сообщает об этом провайдеру подписки заголовком запроса.

**🔎 Неудачные соединения**
- На экране соединений появилась вкладка с теми, что не удались. Они хранятся только в памяти.

**🗺️ Установщики стали меньше**
- Геобаз внутри установщика больше нет. Приложение скачивает нужные профилю при первом подключении, поэтому для него нужен доступ к адресу загрузки.

**🔧 Для авторов профилей**
- `fallback-urls` для HTTP-провайдеров прокси и правил: следующий адрес пробуется и тогда, когда в ответе веб-страница, повреждённый файл или нет ничего пригодного. Адрес на другом хосте никогда не получает токены основного, поэтому зеркало, которому нужен токен, должно содержать его в своём адресе.
- `tun.udp-session-limit` (по умолчанию 4096) не даёт программам с тысячами UDP-сокетов занять все порты системы.
- Sudoku v2 с HTTP-маской поверх обычного HTTP больше не теряет соединения время от времени.
- Проверки узлов понимают `min-bytes` и `stall` и тогда читают тело ответа, а не только заголовки.
- `finalmask`: более строгая проверка настроек, списки портов в `udphop`, отдельные длина и задержка для каждой части в `fragment`.

**⚠️ Что изменилось в поведении**
- `support-x25519mlkem768: false` теперь значит «никогда». Узел с этой строкой не подключится к серверу, который требует гибридный обмен ключами; уберите строку, и ядро выберет само.
- Компактная запись `xdns` теперь ошибка: соединение через неё не могло работать. Профиль загружается, узел не подключается, в логе ядра показана текущая запись.
- `xmc` работает с Xray до 26.11.9: в более новых версиях формат изменился.

**🔒 Приватность**
- В ошибках загрузки больше не видно адреса подписки.
- Перенаправление провайдера на другой сайт больше не передаёт туда адрес подписки и её токены.

**🩹 Исправления соединений**
- После смены сети, например с Wi-Fi на кабель, серверы из `nameserver-policy` и `proxy-server-nameserver-policy` больше не зависают на соединениях старой сети.
- XHTTP packet-up: если часть отправки потерялась по дороге, соединение завершается через 30 секунд без данных, а не висит.
- VLESS Encryption с 0-RTT на macOS и Linux: первые соединения после выхода компьютера из сна больше не срываются из-за просроченного билета.
- DNS-запрос по обычному UDP, который потерялся в пути, отправляется снова через секунду, а не завершается ошибкой через пять.
- Группы прокси: соединение, отменённое самим приложением, больше не засчитывается серверу как отказ, а один сбой запускает одну проверку группы.
- XHTTP расходует меньше памяти: закрытые соединения освобождаются сразу.
- XHTTP: конец отправки больше не теряется, если соединение закрывается сразу после неё.
- `mux.cool`: приостановленная загрузка или закрытое соединение больше не задерживают остальные, а новые соединения обходят канал, который перестал отвечать.

**📌 Известные ограничения**
- Windows на ARM64: приложение нативное, а ядро внутри него собрано для x64 и работает через эмуляцию x64 в Windows 11, как и в 1.0.0.
- Windows: стратегии Desync с TCP-приманкой изредка не срабатывают, причина пока неизвестна ([#178](https://github.com/Nemu-x/SlothClash/issues/178)).

## Sloth Clash desktop `1.0.0` — 2026-12-19

### English

**🔏 The Windows installer is now signed**
- The x64 and ARM64 installers carry a digital signature from SignPath Foundation, so Windows shows a verified publisher instead of "Unknown publisher". SmartScreen may still warn for a while after a new release.
- Free code signing provided by [SignPath.io](https://about.signpath.io), certificate by [SignPath Foundation](https://signpath.org). See the [code signing policy](https://github.com/Nemu-x/SlothClash/blob/main/docs/CODE_SIGNING.md).

**🔒 Privacy**
- New switch in Settings: **Show exit IP and country flags**. When it is off, the app makes no requests to ipify.org, ipwho.is or flagcdn.com. It is on by default, as before.
- The Windows installer shows what the app sends and to whom, and offers the same choice. Upgrades remember it.
- A [privacy policy](https://github.com/Nemu-x/SlothClash/blob/main/docs/PRIVACY.md) lists the requests the app makes and how to turn them off where that is possible.

### Русский

**🔏 Установщик для Windows теперь подписан**
- Установщики x64 и ARM64 имеют цифровую подпись SignPath Foundation, и Windows показывает проверенного издателя вместо «Неизвестный издатель». SmartScreen ещё какое-то время может предупреждать после выхода новой версии.
- Подпись кода бесплатно предоставляет [SignPath.io](https://about.signpath.io), сертификат — [SignPath Foundation](https://signpath.org). Подробнее в [политике подписи](https://github.com/Nemu-x/SlothClash/blob/main/docs/CODE_SIGNING.md) (на английском).

**🔒 Приватность**
- Новый переключатель в Настройках: **Показывать IP выхода и флаги стран**. Если он выключен, приложение не обращается к ipify.org, ipwho.is и flagcdn.com. По умолчанию включён, как и раньше.
- Установщик для Windows показывает, что и кому отправляет приложение, и предлагает тот же выбор. При обновлении он сохраняется.
- [Политика конфиденциальности](https://github.com/Nemu-x/SlothClash/blob/main/docs/PRIVACY.md) (на английском) перечисляет запросы приложения и способы отключить их там, где это возможно.

## Sloth Clash desktop `0.12.0` — 2026-12-13

> ℹ️ **You may be asked once to reinstall the helper service** after this update: the core changed. On Windows the installer handles it; on macOS and Linux click the banner and accept the prompt.

### English

**🛰️ Mihomo core updated to `v1.19.35`**
- New in the core: `dns.fake-ip-disable-mapping` (turns off the redir-host mapping in fake-ip mode), a configurable HTTP/2 stream receive window for XHTTP, WebSocket for GOST relay, an optional `userkey` for Snell v6 nodes.
- Fixes: DIRECT UDP no longer loops back on itself when the outbound port matches the source port (macOS), IPv6 issues in TUN, `PROCESS-NAME` / `PROCESS-PATH` rules no longer miss on Linux when a process exits during the lookup, domains are always matched in lowercase, ShadowTLS v2 works with the X25519MLKEM768 key share, TUIC applies `ech-opts`, XHTTP no longer reuses expired connections or panics when the system clock is wrong, a connection that closes before sending anything no longer makes the sniffer skip that destination, Hysteria2 share links with port hopping on IPv6 and with encoded passwords import correctly, the DNS cache forgets lookups in flight when connections are reset. mieru 3.40.0, sing-tun 0.4.30.
- All Sloth Clash core changes (XDrive, Desync, REALITY, finalmask and the rest) carry over unchanged.

**🔒 Security updates**
- The app and the core are built with Go 1.26.12, which fixes GO-2026-7049, GO-2026-7051 and GO-2026-7052 in `net/http`. `golang.org/x/net` moves to v0.64.0.
- The script editor's HTML sanitizer (DOMPurify) moves to 3.5 (GHSA-hrxw-jjj6-2g2j).

### Русский

**🛰️ Ядро mihomo обновлено до `v1.19.35`**
- Новое в ядре: `dns.fake-ip-disable-mapping` (отключает сопоставление redir-host в режиме fake-ip), настраиваемое окно приёма потока HTTP/2 для XHTTP, WebSocket для GOST relay, необязательный `userkey` для узлов Snell v6.
- Исправления: DIRECT UDP больше не зацикливается сам на себя, когда исходящий порт совпадает с портом источника (macOS), проблемы IPv6 в TUN, правила `PROCESS-NAME` / `PROCESS-PATH` на Linux больше не промахиваются, если процесс завершился во время поиска, домены всегда сравниваются в нижнем регистре, ShadowTLS v2 работает с обменом ключами X25519MLKEM768, TUIC применяет `ech-opts`, XHTTP больше не переиспользует истёкшие соединения и не падает при неверных системных часах, соединение, закрытое без единого байта, больше не заставляет сниффер пропускать этот адрес, ссылки Hysteria2 с прыжками портов на IPv6 и с закодированным паролем импортируются правильно, кэш DNS забывает незавершённые запросы при сбросе соединений. mieru 3.40.0, sing-tun 0.4.30.
- Все изменения ядра Sloth Clash (XDrive, Desync, REALITY, finalmask и остальные) перенесены без изменений.

**🔒 Обновления безопасности**
- Приложение и ядро собраны на Go 1.26.12, где исправлены GO-2026-7049, GO-2026-7051 и GO-2026-7052 в `net/http`. `golang.org/x/net` обновлён до v0.64.0.
- Санитайзер HTML редактора скриптов (DOMPurify) обновлён до 3.5 (GHSA-hrxw-jjj6-2g2j).

## Sloth Clash desktop `0.11.0` — 2026-11-19

> ℹ️ **You may be asked once to reinstall the helper service** after this update: the core changed. On Windows the installer handles it; on macOS and Linux click the banner and accept the prompt.

### English

**🎭 Xray finalmask on VLESS and Trojan**
- New `finalmask` block on `vless` and `trojan` proxies: Xray's chain of masks between the socket and TLS / REALITY, written as in Xray (first entry outermost, `settings` nesting optional). TCP masks: `header-custom`, `fragment`, `sudoku`, `xmc`. UDP masks (`noise`, `header-custom`, `sudoku`, `udphop`, `xdns`) apply to VLESS over XHTTP with `alpn: [h3]` only. Xray's camelCase keys (`maxSplit`, `randRange`) are understood, so a block copied from Xray JSON or a panel works as is; `xdns` also accepts the older compact `<domain>+udp://<server>` spelling.
- Every mask dials through the proxy's own dialer, so `interface-name`, `routing-mark`, `auto-detect-interface` and `dialer-proxy` apply to it.
- A block the core cannot use does not fail the subscription: the node loads, the core log says `unusable finalmask, the proxy will not connect`, and the node refuses every connection instead of going out without its masks. That covers bad options, unknown masks, UDP masks on another network, any mask on `network: xdrive`, and `xicmp`.
- `xicmp` is not supported: its ICMP sockets do not go through the proxy's dialer, so with TUN they would loop back into the app's own tunnel.
- Remnawave does not put `finalmask` into its mihomo output by itself. Panel operators add it with a Host Mapper operation on the host: `{"mihomo": [{"op": "copy", "from": "$host.streamOverrides.finalMask", "to": "finalmask"}]}`. Sloth Clash's subscription User-Agent matches Remnawave's default "Mihomo Clients" rule, so the block arrives unless the rules were changed.
- Known limit: a pasted `vless://` link keeps only the `fragment` part of Xray's `fm` parameter; other masks from a link are dropped. Subscriptions in mihomo format carry the full block.

**🦊 Firefox 156 / 160 fingerprint**
- New `client-fingerprint` names `firefox156` and `firefox160` (and Xray's `hellofirefox_156`, `hellofirefox_160`): the current Firefox hello, checked against real browser captures. `firefox` itself stays Firefox 148, as in stock mihomo. If the new hello cannot be applied to a connection, the core falls back to Firefox 148 and logs it.

### Русский

**🎭 Xray finalmask на VLESS и Trojan**
- Новый блок `finalmask` у прокси `vless` и `trojan`: цепочка масок Xray между сокетом и TLS / REALITY, записывается как в Xray (первая запись внешняя, вложенность `settings` необязательна). TCP-маски: `header-custom`, `fragment`, `sudoku`, `xmc`. UDP-маски (`noise`, `header-custom`, `sudoku`, `udphop`, `xdns`) работают только для VLESS поверх XHTTP с `alpn: [h3]`. Ключи Xray в camelCase (`maxSplit`, `randRange`) понимаются, так что блок, скопированный из JSON Xray или из панели, работает как есть; `xdns` принимает и старую компактную запись `<domain>+udp://<server>`.
- Каждая маска подключается через dialer самого прокси, поэтому на неё действуют `interface-name`, `routing-mark`, `auto-detect-interface` и `dialer-proxy`.
- Блок, который ядро не может использовать, не ломает подписку: узел загружается, в логе ядра пишется `unusable finalmask, the proxy will not connect`, и узел отказывает во всех соединениях, а не уходит в сеть без масок. Это неверные параметры, неизвестные маски, UDP-маски на другом транспорте, любые маски на `network: xdrive` и `xicmp`.
- `xicmp` не поддерживается: его ICMP-сокеты идут мимо dialer прокси, и с TUN они заворачивались бы обратно в туннель самого приложения.
- Remnawave сам не добавляет `finalmask` в выдачу для mihomo. Операторы панели добавляют его операцией Host Mapper на хосте: `{"mihomo": [{"op": "copy", "from": "$host.streamOverrides.finalMask", "to": "finalmask"}]}`. User-Agent подписки Sloth Clash попадает в стандартное правило Remnawave «Mihomo Clients», так что блок приходит, если правила не меняли.
- Известное ограничение: из вставленной ссылки `vless://` берётся только часть `fragment` параметра Xray `fm`; остальные маски из ссылки отбрасываются. Подписки в формате mihomo передают блок целиком.

**🦊 Отпечаток Firefox 156 / 160**
- Новые имена `client-fingerprint` `firefox156` и `firefox160` (и имена Xray `hellofirefox_156`, `hellofirefox_160`): актуальный hello Firefox, сверенный с реальными записями браузера. Сам `firefox` остаётся Firefox 148, как в стоковом mihomo. Если новый hello нельзя применить к соединению, ядро откатывается на Firefox 148 и пишет об этом в лог.

## Sloth Clash desktop `0.10.1` — 2026-11-14

> ℹ️ **You may be asked once to reinstall the helper service** after this update: the core changed. On Windows the installer handles it; on macOS and Linux click the banner and accept the prompt.

### English

**🧩 XHTTP: share links with data in headers work**
- XHTTP nodes that send upload data in request headers or cookies (`uplink-data-placement: header` or `cookie`) without an `uplink-data-key` now use the standard names `X-Data-0`, `X-Data-1`, ... (`x_data_0`, ... for cookies), as Xray servers expect. Before, such nodes sent headers named `-0`, `-1` and never connected; share links leave the key out when it is the default, so they were affected. Nodes with an explicit key are unchanged.

**🔒 XDrive: templated storage refused**
- XDrive nodes with `service: template` are now refused, like `service: local` already was, wherever they come from: subscriptions, providers, manual and local profiles. A template lets the config choose the method, address, headers and body of HTTP requests sent from your computer, including to devices on your local network, as soon as a node is tested. Such a node keeps its name but shows as disabled and carries no traffic; Google Drive XDrive nodes are unaffected.

**🔧 Fixes**
- VLESS over XDrive: one slow or cancelled connection no longer breaks every other connection sharing the same XDrive session; a session whose storage stops accepting writes for 30 s is dropped and replaced; idle sessions close after 16 s instead of polling the storage forever. Storage HTTPS now trusts the same certificate roots as the rest of the core.
- An XDrive node on a storage service this app does not run (anything but Google Drive, for example `s3` from newer Xray or a misspelled name) no longer makes a whole subscription or provider fail to load; the other nodes work. In profiles the app builds, that node shows as disabled (REJECT); in providers the core downloads itself, it fails when used with `xdrive service "s3" is not supported by this build` and sends nothing over the network.
- The subscription `User-Agent` now says which Citrus release the client is compatible with, the way Citrus itself does: `clash.meta/v1.19.34 citrus/v1.0.0-beta.3 SlothClash/0.10.1`. Panels that serve Citrus features by the `citrus/` token now recognise SlothClash; the capability list in brackets is gone. The `clash.meta/` prefix and the core version stay first, so format and protocol selection on other panels is unchanged.
- gRPC proxies: a server that sends a long run of empty gRPC frames can no longer crash the core (the reader used to call itself once per frame); a frame whose payload length is larger than its message is now refused.
- XHTTP: read and write deadlines are now separate and only end an operation that is still running when they pass. Before, any deadline closed the whole connection even while it was idle, and setting one direction moved the other, which could drop idle multiplexed (smux, yamux) sessions over XHTTP.
- A broken `vless://` or `vmess://` link in a subscription the core downloads itself no longer writes the whole link, with its UUID and keys, to the log; the warning names only the server and the node.
- A config or subscription with `external-ui: ./` (or any directory that holds the core's own files) no longer makes the core serve its working directory, the running config with its secret and node credentials included, at `/ui` without the controller password. The dashboard is turned off for such a config with a warning in the log; dashboards in a subdirectory such as `ui` work as before.
- Closing an inbound listener (SOCKS, HTTP, mixed, Shadowsocks, VMess, VLESS, Trojan and others) while its accept loop was still running was a data race in the core. No crash or wrong behaviour from it has been seen; it showed up only in the core's own race-detector tests, where a listener is closed twice. The flag the two sides share is now synchronized.
- A node with a malformed per-proxy `reality-opts.client-version` no longer makes the whole subscription fail to load: the value is ignored with a warning in the core log and the node uses the global REALITY client version. The same goes for the new `fragment-opts`, `mux.cool` and `reality-opts.mlkem-client-fingerprint` keys below; only `reality-opts.mldsa65-verify`, which pins the server's identity, still fails the config when it is wrong.
- Windows: on small or high-scaling screens (for example 1920×1080 at 150%, or 1366×768 at 125%) the main window no longer opens with its title bar above the top edge of the screen, where it could not be moved or closed. The window is shrunk to fit the screen; large screens keep the usual size. Thanks to @Intteger157.

**🛰️ Core: stock configs behave like stock mihomo**
- REALITY's automatic post-quantum key-share choice no longer flips on network trouble. Only a server that actually answered with its cover site's certificate counts as a key-share mismatch; timeouts, resets and dial errors are ignored, so a flaky network can no longer switch an older Xray server to the post-quantum share and break it.
- REALITY never replaces your fingerprint with Chrome's any more. `firefox` and `safari` use their current post-quantum hellos when a server needs one; other fingerprints (`ios`, `edge`, random) send their own hello unchanged. With `reality-mlkem: off`, `support-x25519mlkem768` behaves exactly as in stock mihomo.
- The `/proxies/{name}/delay` API answers as in stock mihomo again (stock timeout handling, `504 {"message":"Timeout"}`, latency reported for an unexpected status). The detailed errors the app's own probes use are opt-in with `detail=1`.
- `client-fingerprint` names of stock mihomo are case-sensitive again (as in stock mihomo); only Xray-only names such as `HelloChrome_131` are matched case-insensitively.
- Quieter logs: the REALITY policy line on every config load and the OpenVPN "no server identity check" note are now debug-level; failed delay tests no longer write warnings.

**🛰️ REALITY: Xray 26.11.9 and the Chrome 155 fingerprint**
- New `client-fingerprint` names `chrome155` and `hellochrome_155`: the Chrome 155 hello that Xray 26.11.9 and Citrus beta.3 send by default, checked against a real Chrome 155 capture. `chrome` itself stays Chrome 133, as in stock mihomo (`chrome133` names it explicitly); Xray's `hellochrome_auto` now means Chrome 155, as in Xray.
- REALITY reports client version `26.11.9` by default (was `26.10.29`), the Xray release the core is checked against. It only matters for servers that set `minClientVer` / `maxClientVer`; an explicit `reality-client-version` still wins.
- Automatic post-quantum key-share choice now also learns servers that drop the connection instead of answering (for example when the server's cover site is unreachable): after three such failures in a row it tries the other key share once and keeps it if it works. Such failures still never switch a server that has already been confirmed.
- New `reality-opts.mlkem-client-fingerprint`: the fingerprint a REALITY proxy uses only for handshakes with the post-quantum key share, for example `firefox` on a proxy whose `client-fingerprint` is `ios` (which has no such share and cannot reach Xray 26.9.8+ servers otherwise). A fingerprint without the share, or an unknown one, is ignored with a warning in the core log and the proxy loads as if the key were not set. Without the key nothing changes.
- REALITY nodes without a `client-fingerprint` (for example share links with no `fp=`) now connect with the `chrome` fingerprint, as Xray clients do, instead of failing every connection with "REALITY is based on uTLS, please set a client-fingerprint". `chrome` stays Chrome 133 here. `client-fingerprint: none` still fails as before, and nodes with an explicit fingerprint are unchanged.

**🛰️ Mihomo core updated to `v1.19.34`**
- New in the core: Snell v6 (`version: 6` with `mode: default`, `unshaped` or `unsafe-raw`; v6 needs a PSK of 12 to 255 bytes), several users on a Shadowsocks listener, `tcp-idle-timeout` for the mieru listener. Fixes: bytes an HTTP proxy sends right after its `CONNECT` answer are no longer lost, SSH clients close when the connection breaks, TUN auto-route rules, an overflow in SOCKS domain lengths, `httpupgrade` share links, EasyTier data-plane stalls, a proxy-provider without its own `age-secret-key` falls back to the global one, and TCP Fast Open on current Go releases.
- A Snell v6 node or listener with `mode: unsafe-raw` still loads, as in stock mihomo, but the core now logs a warning for it when the config loads: this mode does not use the PSK, so there is no authentication and no encryption and the traffic is plaintext; an `unsafe-raw` listener is an open proxy. Use `default` or `unshaped`.
- The TLS fingerprint library moved to a new major version: `firefox` is now Firefox 148 and `safari` Safari 26.3, both with the post-quantum key share, exactly as in stock mihomo `v1.19.34`. Sloth Clash's own copy of these two hellos is gone. With `reality-mlkem: off` and `support-x25519mlkem768: true`, `firefox` and `safari` now send the post-quantum share, as stock mihomo does.
- The core is built with Go 1.26.11 (was 1.26.10), which fixes GO-2026-6859 in `net/http`; the app itself already moved to it.
- `client-fingerprint: hellofirefox_148` and `hellosafari_26_3` (Xray's names, as in share links) now send the real Firefox 148 and Safari 26.3 hellos, the same ones `firefox` and `safari` now send. Before, they fell back to Firefox 120 and Safari 16.0, which have no post-quantum key share.

**🧩 More Citrus configs work**
- `tls.ca-roots` (`both`, `bundle` or `system`) chooses which root certificates the core trusts: with `bundle` it uses only the built-in Mozilla list and ignores certificates installed on the device. `tls.ca-denylist: true` refuses connections whose certificate chain goes through a state interception CA (Russian Trusted Root / Sub CA, Kazakhstan's Qaznet and ISCA roots). Both are off unless the config sets them; the built-in list adds about 200 KB to the core.
- `geox-sha256` pins the GeoIP, GeoSite, MMDB and ASN databases by SHA-256: a download with another hash is refused and the previous file is kept. Without a pin nothing changes.

**✂️ Splitting the TLS hello (`fragment-opts`)**
- New per-proxy `fragment-opts` (`packets`, `length`, `delay`, `max-split`, as in Xray's `fragment`): splits the TLS hello of a proxy's connections into small pieces, so networks that block by reading the server name from the first packet cannot read it. VLESS and VMess share links with Xray's `fm` parameter get the same setting. A block the core cannot use is ignored with a warning in the core log; the node loads without splitting instead of failing the whole subscription. Off unless a proxy sets it.
- VLESS links the app converts itself (a pasted link, or a subscription that is a list of links) now keep the `fm` fragment setting too, with the same values and checks as the core; before, the app dropped it. An `fm` that does not parse is left out, the node still imports.

**⚡ Faster downloads, less memory per connection**
- Downloads through TLS-based proxies (Trojan, VLESS and VMess over TLS, REALITY) are faster and use less CPU: the core now decrypts ahead while it writes and sends what it has decrypted in one write instead of one per TLS record. In a local benchmark 16 parallel Trojan downloads went from 2.1 to 2.9 GB/s with about a quarter less CPU per GB; a single download was about 18 % faster.
- An idle connection through such a proxy holds about 22 KB less memory (2000 idle Trojan connections: 140 MB → 96 MB). Shadowsocks, uploads and `DIRECT` connections behave as before.
**🚀 XHTTP packet-up: faster upload**
- In `packet-up` mode the core no longer waits for the server's answer to each upload request before sending the next one: like Xray's own client, it keeps up to 8 requests in flight, and the first data after a pause goes out at once instead of after `sc-min-posts-interval-ms`. In our lab upload got up to a third faster with no added delay, 60-80 % faster with a 30 ms round trip and about a quarter faster with 100 ms (Xray 24.12.31 and 26.11.9, Citrus); behind an nginx HTTP/2 front with a 50 ms round trip it went from 9 to 56 Mbit/s. Works with every Xray server from 24.12.31 on, Citrus and mihomo, including servers with a lowered `sc-max-buffered-posts` (down to 7, 8 for Citrus). Nodes with `alpn: [http/1.1]` keep waiting for each answer.

**🔀 VLESS: Xray mux (`mux.cool`)**
- New opt-in `mux.cool` block on VLESS nodes (`enabled`, `max-concurrency`, `max-connections`, `max-carriers`, `xudp-concurrency`, `xudp-proxy-udp443`, the same names as in Veles): the node's TCP connections and UDP share a few VLESS connections the way Xray's `mux` does, with UDP as XUDP. UDP to port 443 (QUIC) is refused by default so browsers fall back to TCP; `allow` carries it over the mux, `skip` sends it over a plain connection. It cannot be combined with `smux`, a Vision `flow` or XDrive: on such a node, or with values the core cannot use, the block is ignored with a warning in the core log that names the conflict, and the node works without the mux. Nodes without the block are unchanged.

### Русский

**🧩 XHTTP: ссылки с данными в заголовках работают**
- Узлы XHTTP, которые передают данные отправки в заголовках или cookie запроса (`uplink-data-placement: header` или `cookie`) без `uplink-data-key`, теперь используют стандартные имена `X-Data-0`, `X-Data-1`, ... (`x_data_0`, ... для cookie), как ждут серверы Xray. Раньше такие узлы слали заголовки `-0`, `-1` и не подключались; в ссылках ключ по умолчанию не указывается, поэтому они были затронуты. Узлы с явным ключом не изменились.

**🔒 XDrive: шаблонное хранилище отключено**
- Узлы XDrive с `service: template` теперь отклоняются, как уже отклонялся `service: local`, откуда бы они ни пришли: подписки, провайдеры, ручные и локальные профили. Шаблон позволяет конфигу задавать метод, адрес, заголовки и тело HTTP-запросов, которые отправляются с вашего компьютера, в том числе на устройства в локальной сети, сразу при проверке узла. Такой узел сохраняет имя, но показывается отключённым и не пропускает трафик; узлы XDrive с Google Drive не затронуты.

**🔧 Исправления**
- VLESS через XDrive: одно медленное или отменённое соединение больше не ломает все остальные соединения в той же сессии XDrive; сессия, хранилище которой 30 с не принимает запись, закрывается и заменяется новой; простаивающие сессии закрываются через 16 с, а не опрашивают хранилище бесконечно. HTTPS к хранилищу теперь доверяет тем же корневым сертификатам, что и остальное ядро.
- Узел XDrive на сервисе хранилища, который приложение не запускает (всё, кроме Google Drive, например `s3` из новых Xray или название с опечаткой), больше не ломает загрузку всей подписки или провайдера; остальные узлы работают. В профилях, которые собирает приложение, такой узел показывается отключённым (REJECT); в провайдерах, которые ядро скачивает само, он при использовании выдаёт ошибку `xdrive service "s3" is not supported by this build` и ничего не отправляет в сеть.
- `User-Agent` подписки теперь сообщает, с каким релизом Citrus совместим клиент, так же как это делает сам Citrus: `clash.meta/v1.19.34 citrus/v1.0.0-beta.3 SlothClash/0.10.1`. Панели, которые выдают возможности Citrus по токену `citrus/`, теперь узнают SlothClash; список возможностей в скобках убран. Префикс `clash.meta/` и версия ядра остаются первыми, так что выбор формата и протоколов на других панелях не меняется.
- Прокси gRPC: сервер, который шлёт длинную серию пустых кадров gRPC, больше не может уронить ядро (раньше чтение вызывало себя на каждый кадр); кадр, длина данных которого больше его сообщения, теперь отклоняется.
- XHTTP: сроки чтения и записи теперь раздельные и завершают только операцию, которая ещё идёт к моменту срока. Раньше любой срок закрывал всё соединение, даже простаивающее, а установка одного направления сдвигала другое, из-за чего могли рваться простаивающие мультиплексированные сессии (smux, yamux) поверх XHTTP.
- Сломанная ссылка `vless://` или `vmess://` в подписке, которую ядро скачивает само, больше не пишет в лог всю ссылку с UUID и ключами; в предупреждении только сервер и имя узла.
- Конфиг или подписка с `external-ui: ./` (или любым каталогом, где лежат файлы самого ядра) больше не заставляют ядро отдавать по `/ui` без пароля контроллера свой рабочий каталог, включая текущий конфиг с секретом и данными узлов. Для такого конфига дашборд выключается с предупреждением в логе; дашборды в подкаталоге, например `ui`, работают как раньше.
- Закрытие входящего листенера (SOCKS, HTTP, mixed, Shadowsocks, VMess, VLESS, Trojan и других) во время работы его цикла приёма соединений было гонкой данных в ядре. Падений или неправильного поведения из-за неё не замечено; она проявлялась только в собственных тестах ядра с детектором гонок, где листенер закрывается дважды. Общий для обеих сторон флаг теперь синхронизирован.
- Узел с неверным `reality-opts.client-version` больше не мешает загрузить всю подписку: значение игнорируется с предупреждением в логе ядра, и узел использует общую версию клиента REALITY. Так же ведут себя новые ключи `fragment-opts`, `mux.cool` и `reality-opts.mlkem-client-fingerprint` ниже; только `reality-opts.mldsa65-verify`, который закрепляет подлинность сервера, при ошибке по-прежнему не даёт загрузить конфиг.
- Windows: на небольших экранах или при крупном масштабе (например, 1920×1080 при 150% или 1366×768 при 125%) главное окно больше не открывается с заголовком за верхним краем экрана, где его нельзя было подвинуть или закрыть. Окно уменьшается под экран; на больших экранах размер прежний. Спасибо @Intteger157.

**🛰️ Ядро: обычные конфиги работают как в обычном mihomo**
- Автоматический выбор постквантовой доли ключа в REALITY больше не переключается из-за сбоев сети. Несовпадением доли ключа считается только ответ сервера сертификатом сайта-прикрытия; таймауты, сбросы и ошибки подключения игнорируются, поэтому нестабильная сеть больше не переводит старый сервер Xray на постквантовую долю и не ломает его.
- REALITY больше никогда не подменяет ваш отпечаток на Chrome. `firefox` и `safari` используют свои актуальные постквантовые hello, когда серверу это нужно; остальные отпечатки (`ios`, `edge`, случайный) отправляют свой hello без изменений. С `reality-mlkem: off` ключ `support-x25519mlkem768` работает ровно как в обычном mihomo.
- API `/proxies/{name}/delay` снова отвечает как в обычном mihomo (обычный таймаут, `504 {"message":"Timeout"}`, задержка при неожиданном статусе). Подробные ошибки, которые использует само приложение, включаются параметром `detail=1`.
- Имена `client-fingerprint` из обычного mihomo снова чувствительны к регистру (как в обычном mihomo); без учёта регистра сравниваются только имена Xray, например `HelloChrome_131`.
- Меньше шума в логах: строка политики REALITY при каждой загрузке конфига и заметка OpenVPN об отсутствии проверки сервера теперь на уровне debug; неудачные проверки задержки больше не пишут предупреждения.

**🛰️ REALITY: Xray 26.11.9 и отпечаток Chrome 155**
- Новые имена `client-fingerprint` `chrome155` и `hellochrome_155`: hello Chrome 155, который Xray 26.11.9 и Citrus beta.3 отправляют по умолчанию, сверенный с настоящим снимком Chrome 155. Сам `chrome` остаётся Chrome 133, как в обычном mihomo (`chrome133` называет его явно); `hellochrome_auto` из Xray теперь означает Chrome 155, как в Xray.
- REALITY по умолчанию сообщает версию клиента `26.11.9` (было `26.10.29`) — релиз Xray, с которым проверено ядро. Это важно только для серверов с `minClientVer` / `maxClientVer`; явный `reality-client-version` по-прежнему главнее.
- Автоматический выбор постквантовой доли ключа теперь узнаёт и серверы, которые обрывают соединение вместо ответа (например, когда сайт-прикрытие сервера недоступен): после трёх таких сбоев подряд он один раз пробует другую долю ключа и оставляет её, если она работает. Уже подтверждённый сервер такие сбои по-прежнему не переключают.
- Новый `reality-opts.mlkem-client-fingerprint`: отпечаток, который прокси REALITY использует только для рукопожатий с постквантовым ключом, например `firefox` у прокси с `client-fingerprint: ios` (у него такого ключа нет, и без этого он не подключается к серверам Xray 26.9.8+). Отпечаток без такого ключа или неизвестный игнорируется с предупреждением в логе ядра, и прокси загружается так, будто ключа нет. Без ключа ничего не меняется.
- Узлы REALITY без `client-fingerprint` (например, из ссылок без `fp=`) теперь подключаются с отпечатком `chrome`, как клиенты Xray; раньше каждое подключение к ним заканчивалось ошибкой «REALITY is based on uTLS, please set a client-fingerprint». `chrome` здесь по-прежнему Chrome 133. `client-fingerprint: none` по-прежнему не работает, узлы с явно заданным отпечатком не меняются.

**🛰️ Ядро Mihomo обновлено до `v1.19.34`**
- Новое в ядре: Snell v6 (`version: 6` с `mode: default`, `unshaped` или `unsafe-raw`; для v6 нужен PSK длиной от 12 до 255 байт), несколько пользователей на Shadowsocks-листенере, `tcp-idle-timeout` для листенера mieru. Починки: байты, которые HTTP-прокси присылает сразу после ответа на `CONNECT`, больше не теряются, SSH-клиенты закрываются при обрыве соединения, правила auto-route в TUN, переполнение длины домена в SOCKS, ссылки `httpupgrade`, зависания data-plane в EasyTier, proxy-provider без своего `age-secret-key` берёт глобальный, TCP Fast Open на свежих версиях Go.
- Узел или листенер Snell v6 с `mode: unsafe-raw` по-прежнему загружается, как в обычном mihomo, но ядро теперь пишет о нём предупреждение при загрузке конфига: этот режим не использует PSK, то есть нет ни аутентификации, ни шифрования, и трафик идёт открытым текстом; листенер `unsafe-raw` — открытый прокси. Используйте `default` или `unshaped`.
- Библиотека TLS-отпечатков перешла на новую мажорную версию: `firefox` теперь Firefox 148, `safari` — Safari 26.3, оба с постквантовым обменом ключами, ровно как в обычном mihomo `v1.19.34`. Собственная копия этих двух hello в Sloth Clash удалена. При `reality-mlkem: off` и `support-x25519mlkem768: true` `firefox` и `safari` теперь отправляют постквантовый ключ, как и обычный mihomo.
- Ядро собирается Go 1.26.11 (было 1.26.10): в нём исправлена GO-2026-6859 в `net/http`; само приложение уже на нём.
- `client-fingerprint: hellofirefox_148` и `hellosafari_26_3` (имена Xray, как в ссылках) теперь отправляют настоящие hello Firefox 148 и Safari 26.3, те же, что теперь отправляют `firefox` и `safari`. Раньше они заменялись на Firefox 120 и Safari 16.0, у которых нет постквантового ключа.

**🧩 Больше конфигов Citrus работают**
- `tls.ca-roots` (`both`, `bundle` или `system`) задаёт, каким корневым сертификатам доверяет ядро: с `bundle` — только встроенному списку Mozilla, а сертификаты, установленные на устройстве, игнорируются. `tls.ca-denylist: true` отклоняет соединения, цепочка сертификатов которых проходит через государственный CA для перехвата трафика (Russian Trusted Root / Sub CA, казахстанские Qaznet и ISCA). Оба ключа выключены, пока конфиг их не задаст; встроенный список добавляет к ядру около 200 КБ.
- `geox-sha256` закрепляет базы GeoIP, GeoSite, MMDB и ASN по SHA-256: загрузка с другим хешем отклоняется, прежний файл остаётся. Без пина ничего не меняется.

**✂️ Нарезка TLS hello (`fragment-opts`)**
- Новый `fragment-opts` у прокси (`packets`, `length`, `delay`, `max-split`, как `fragment` в Xray): режет TLS hello соединений прокси на мелкие части, чтобы сети, которые блокируют по имени сервера из первого пакета, не могли его прочитать. Ссылки VLESS и VMess с параметром `fm` из Xray получают ту же настройку. Блок, который ядро не может применить, игнорируется с предупреждением в логе ядра: узел загружается без нарезки, а не роняет всю подписку. Выключено, пока прокси его не задаст.
- Ссылки VLESS, которые приложение разбирает само (вставленная ссылка или подписка списком ссылок), теперь тоже сохраняют нарезку из `fm`, с теми же значениями и проверками, что и в ядре; раньше приложение её теряло. Если `fm` не разбирается, он пропускается, а узел всё равно импортируется.

**⚡ Быстрее загрузка, меньше памяти на соединение**
- Загрузка через прокси на TLS (Trojan, VLESS и VMess поверх TLS, REALITY) стала быстрее и тратит меньше процессора: ядро расшифровывает данные наперёд, пока пишет, и отправляет всё расшифрованное одной записью, а не отдельной записью на каждую TLS-запись. В локальном замере 16 параллельных загрузок через Trojan ускорились с 2,1 до 2,9 ГБ/с, а процессора на гигабайт уходит примерно на четверть меньше; одиночная загрузка стала быстрее примерно на 18 %.
- Простаивающее соединение через такой прокси занимает примерно на 22 КБ меньше памяти (2000 простаивающих соединений Trojan: 140 МБ → 96 МБ). Shadowsocks, отправка и соединения `DIRECT` работают как раньше.
**🚀 XHTTP packet-up: быстрее отправка**
- В режиме `packet-up` ядро больше не ждёт ответа сервера на каждый запрос с данными, прежде чем отправить следующий: как и клиент Xray, оно держит в пути до 8 запросов, а первые данные после паузы уходят сразу, а не через `sc-min-posts-interval-ms`. В нашей лаборатории отправка стала быстрее до трети без добавленной задержки, на 60-80 % при задержке 30 мс туда и обратно и примерно на четверть при 100 мс (Xray 24.12.31 и 26.11.9, Citrus); за фронтом nginx с HTTP/2 и задержкой 50 мс скорость выросла с 9 до 56 Мбит/с. Работает со всеми серверами Xray начиная с 24.12.31, Citrus и mihomo, в том числе с уменьшенным `sc-max-buffered-posts` (до 7, у Citrus до 8). Узлы с `alpn: [http/1.1]` по-прежнему ждут каждого ответа.

**🔀 VLESS: мультиплексирование Xray (`mux.cool`)**
- Новый необязательный блок `mux.cool` у узлов VLESS (`enabled`, `max-concurrency`, `max-connections`, `max-carriers`, `xudp-concurrency`, `xudp-proxy-udp443`, те же имена, что в Veles): TCP-соединения и UDP узла идут через несколько общих соединений VLESS, как `mux` в Xray, а UDP передаётся как XUDP. UDP на порт 443 (QUIC) по умолчанию отклоняется, чтобы браузер перешёл на TCP; `allow` пускает его через мультиплексор, `skip` — отдельным обычным соединением. Блок нельзя сочетать со `smux`, с `flow` Vision и с XDrive: на таком узле, как и при значениях, которые ядро не может применить, блок игнорируется с предупреждением в логе ядра, где назван конфликт, и узел работает без мультиплексора. Узлы без блока работают как раньше.

## Sloth Clash desktop `0.10.0` — 2026-10-31

> ℹ️ **You will be asked once to reinstall the helper service** after this update. This release needs helper service 2.6.0, and the core changed; on Windows the installer handles it, on macOS and Linux click the banner and accept the prompt.

### English

**🔓 Desync (experimental): YouTube, Discord and your sites without a VPN**
- Desync makes services work on networks that block them by inspecting the TLS handshake, **without sending that traffic through a VPN**: the connection still goes straight to the real server, only its first packets are reshaped so the filter cannot match them. Strategies are found automatically, tested per service, remembered per network and re-checked in the background. Open it from the Desync chip on Home or **Settings → Desync**. It is marked **Experimental**: it may not work on every network, and its options can still change.
- **Covers** YouTube, Discord (web, plus voice on Windows in TUN mode), and popular services with all their CDN domains so pictures and video load too: Facebook, Instagram, X.
- **My rules**: send any domain, domain suffix or app (by process name) through Desync, directly, or through your VPN. Rules for a destination win over rules for an app.
- **No subscription? "Desync only" profile.** On an empty Home choose *Unblock YouTube & Discord without VPN*: Desync routes, everything else direct, no servers needed.
- **With a subscription, only if you choose it.** When adding a subscription, tick *Connect Desync to this subscription* (always unticked), or turn it on later. Desync runs in front of your subscription, and anything it cannot fix falls back to your subscription's rules (*Through VPN (Desync didn't work here)*). Settings are per profile.
- **Honest checks.** Probes read real data (up to 64 KB over HTTP/2) instead of stopping at the headers, so a connection that opens and then freezes after the first kilobytes counts as a failure, not a success.
- **For providers:** `X-Desync-Desktop-Mode: off | deny` on an HTTPS subscription switches Desync off for it or forbids it; a provider cannot switch it on. Every header the client sends and reads is now documented on the wiki (*Subscription Headers*).
- **Copy diagnostics** produces an anonymised report (no URLs, names or IPs) to attach to a bug report.

**🛰️ REALITY: works with current Xray servers**
- Fixes timeouts against Xray 26.9.8+ (which requires the post-quantum `X25519MLKEM768` key share) and against servers that set `minClientVer`. The core now learns per server which handshake it needs, sends a current client version, and offers `reality-mlkem` / `reality-client-version` settings for the stubborn cases.
- `firefox` and `safari` fingerprints now send current Firefox 148 / Safari 26.3 hellos with the post-quantum share, the same ones genuine Xray clients send, instead of silently switching to Chrome's. Checked against Xray 24.12.31 up to 26.10.29.

**🧩 More of your panel's configs just work**
- Configs written for Citrus-based panels load as-is: VLESS over XDrive, `type: chain` groups, per-proxy REALITY client version, `mldsa65-verify`, Xray fingerprint names, comma-separated pins and names, Xray-style ECH, OpenVPN server identity, QUIC `disable-mtu-discovery`, `tcp-connect-timeout`, `sniffer.skip-threshold`, `dns.serve-expired`. The subscription `User-Agent` now lists these capabilities, so panels can hand them out only to clients that support them.

**🏢 Corporate VPN**
- **Certificate rotation handled.** When the gateway renews its certificate, you now get a clear prompt showing the new certificate to trust, instead of an endless failure caused by the old pinned certificate. Nothing is ever trusted automatically and TLS verification is never turned off.
- **macOS 12 and newer.** The macOS OpenConnect component is now built for macOS 12+; the previous one needed macOS 14 (Apple silicon) or 15 (Intel).

**📺 Remote control for paired devices**
- From a paired device's page you can now pick nodes and run delay tests, switch mode and profiles, update providers, list and close connections, and watch live traffic and logs, not just turn the VPN on and off.

**🔧 Smaller improvements and fixes**
- Connections: close a single connection, or every connection matching your search.
- Subscriptions: failed updates are shown and retried sensibly instead of being swallowed, and "updated" means a new config was actually downloaded. Profiles created by older versions keep auto-updating after their first manual refresh.
- Large subscriptions, connection lists and proxy lists are no longer silently cut off at an internal size limit (which could drop nodes); limits were raised to measured realistic sizes and an oversized response is now reported as an error.
- Under the hood: the desktop backend and UI were reorganised into smaller modules, with new test harnesses for the core lifecycle and golden tests for the generated config. Go 1.26.10 toolchain.
- **Mihomo core updated to `v1.19.33`**, built with our patch series in every release.

### Русский

**🔓 Desync (экспериментально): YouTube, Discord и ваши сайты без VPN**
- Desync заставляет сервисы работать в сетях, которые блокируют их по TLS-рукопожатию, **не пропуская этот трафик через VPN**: соединение по-прежнему идёт напрямую к настоящему серверу, меняются только его первые пакеты, чтобы фильтр не мог их распознать. Стратегии подбираются автоматически, проверяются для каждого сервиса, запоминаются для каждой сети и перепроверяются в фоне. Открывается из чипа Desync на главной или **Настройки → Desync**. Функция помечена как **экспериментальная**: может работать не во всех сетях, а её настройки ещё могут меняться.
- **Покрывает** YouTube, Discord (веб, плюс голос на Windows в режиме TUN) и популярные сервисы со всеми их CDN-доменами, чтобы грузились картинки и видео: Facebook, Instagram, X.
- **Мои правила**: любой домен, суффикс домена или приложение (по имени процесса) можно отправить через Desync, напрямую или через VPN. Правило для адреса важнее правила для приложения.
- **Нет подписки? Профиль «Только Desync».** На пустой главной выберите *Разблокировать YouTube и Discord без VPN*: маршруты Desync, всё остальное напрямую, серверы не нужны.
- **С подпиской — только по вашему решению.** При добавлении подписки отметьте *Подключить Desync к этой подписке* (по умолчанию всегда снято) или включите позже. Desync работает перед подпиской, а то, что он исправить не смог, возвращается в правила подписки (*Через VPN (Desync здесь не помог)*). Настройки у каждого профиля свои.
- **Честные проверки.** Проверка читает реальные данные (до 64 КБ по HTTP/2), а не останавливается на заголовках, поэтому соединение, которое открылось и замёрзло после первых килобайт, считается неудачей, а не успехом.
- **Для провайдеров:** заголовок `X-Desync-Desktop-Mode: off | deny` у HTTPS-подписки выключает для неё Desync или запрещает его; включить его провайдер не может. Все заголовки, которые клиент отправляет и читает, теперь описаны в вики (*Заголовки подписки*).
- **Скопировать диагностику** даёт обезличенный отчёт (без ссылок, имён и IP) — приложите его к сообщению об ошибке.

**🛰️ REALITY: работает с актуальными серверами Xray**
- Исправлены таймауты на Xray 26.9.8+ (там обязательна постквантовая доля ключа `X25519MLKEM768`) и на серверах с `minClientVer`. Ядро само запоминает, какое рукопожатие нужно каждому серверу, отправляет актуальную версию клиента и даёт настройки `reality-mlkem` / `reality-client-version` для упрямых случаев.
- Отпечатки `firefox` и `safari` теперь отправляют актуальные hello Firefox 148 / Safari 26.3 с постквантовой долей — такие же, как настоящие клиенты Xray, — вместо молчаливой подмены на Chrome. Проверено на Xray от 24.12.31 до 26.10.29.

**🧩 Больше конфигов панелей работают сразу**
- Конфиги для панелей на Citrus загружаются как есть: VLESS через XDrive, группы `type: chain`, версия клиента REALITY для отдельного прокси, `mldsa65-verify`, имена отпечатков Xray, пины и имена через запятую, ECH в формате Xray, идентификация сервера OpenVPN, `disable-mtu-discovery` для QUIC, `tcp-connect-timeout`, `sniffer.skip-threshold`, `dns.serve-expired`. `User-Agent` подписки теперь перечисляет эти возможности, чтобы панели отдавали их только поддерживающим клиентам.

**🏢 Корпоративный VPN**
- **Смена сертификата шлюза.** Когда шлюз обновляет сертификат, теперь появляется понятный запрос с новым сертификатом для доверия, а не бесконечная ошибка из-за старого закреплённого. Ничего не принимается автоматически, проверка TLS никогда не отключается.
- **macOS 12 и новее.** Компонент OpenConnect для macOS теперь собран под macOS 12+; прежний требовал macOS 14 (Apple silicon) или 15 (Intel).

**📺 Удалённое управление подключёнными устройствами**
- Со страницы подключённого устройства теперь можно выбирать узлы и проверять задержку, переключать режим и профили, обновлять провайдеров, смотреть и закрывать соединения, следить за трафиком и логами в реальном времени — а не только включать и выключать VPN.

**🔧 Мелкие улучшения и исправления**
- Соединения: можно закрыть одно соединение или все, подходящие под поиск.
- Подписки: неудачные обновления показываются и повторяются разумно, а не теряются, а «обновлено» значит, что новый конфиг действительно скачан. Профили из старых версий продолжают обновляться автоматически после первого ручного обновления.
- Большие подписки, списки соединений и прокси больше не обрезаются молча на внутреннем лимите размера (из-за чего могли пропадать узлы): лимиты подняты до измеренных реальных размеров, а слишком большой ответ теперь сообщается как ошибка.
- Под капотом: бэкенд и интерфейс разложены на модули поменьше, добавлены тестовые стенды жизненного цикла ядра и эталонные тесты генерируемого конфига. Тулчейн Go 1.26.10.
- **Ядро Mihomo обновлено до `v1.19.33`**, в каждом релизе собирается с нашей серией патчей.

## Sloth Clash desktop `0.9.4` — 2026-10-02

> ℹ️ **You may be asked once to reinstall the helper service** after this update. The privileged service only spawns cores whose hash it has pinned, and the core changed — on Windows the installer re-pins it silently, on macOS click the banner and accept the prompt.

### English

**🐧 Linux: the helper service and TUN mode now actually work**
- Until now the Linux build ran the core in-process and never talked to the privileged helper, so TUN had no root path and "Install service" could not do anything useful (reported on Arch/Garuda, issue #73). The Linux app now uses the same helper as macOS over a unix socket: **Install service** asks for authorisation through polkit (`pkexec`), installs a systemd unit that only your user's group can reach, pins the shipped core by hash exactly like on the other platforms, and the app routes the core through it. TUN mode is then available; Proxy mode keeps working without the helper as before.
- No polkit on your system, or the prompt was dismissed? The app shows the exact `sudo …` command to run once instead; the files it points at are kept in the app data directory, not in `/tmp` (which is often mounted no-exec).
- If the service is installed but its socket is not up, you get the same "reinstall the helper service" banner as on the other platforms instead of a bare connection error.

**📦 Linux AppImage is now self-contained and updatable**
- The AppImage bundles GTK and WebKitGTK, so it runs on any distro from Ubuntu 22.04 up without installing `webkit2gtk-4.1` first (the old one needed it from the system). It carries update information, so AppImageUpdate and compatible tools can fetch new releases as deltas, and ships AppStream metadata for app stores. Asset names follow the AppImage convention: `SlothClash-x86_64.AppImage` and `SlothClash-aarch64.AppImage` (the old `SlothClash-linux-*.AppImage` links stop working with this release). Submitted to the AppImage catalog.

**🐛 "Reinstall the helper service" banner did not appear when it was needed — fixed**
- After a core update, macOS users saw a raw `HTTP 503 … does not match any pinned hash` error on Connect and no hint what to do. The app already knew this meant "the helper service is pinned to the previous core, reinstall it", but that flag only reached the banner on the next app start. The banner now appears the moment the condition is detected — at startup, before you even press Connect, or right after a failed connect — with the one-click reinstall.

**🔧 Subscription requests now identify the real core and app version**
- The `User-Agent` on subscription downloads is now `clash.meta/v<core> SlothClash/<version>` (for example `clash.meta/v1.19.32 SlothClash/0.9.4`) instead of a hard-coded `clash.meta/mihomo; SlothClash/1.0`. Panels that pick which protocols to hand out by the client's core version (mikan, among others, gates mieru, sudoku, trusttunnel, shadowquic and Hysteria2 Gecko on it) now receive the right answer. The leading `clash.meta/` is kept on purpose: Marzban and Remnawave select the clash-meta output format by that prefix. If a build has no core version baked in, the UA falls back to `clash.meta/mihomo SlothClash/<version>` rather than inventing a number.

- **Mihomo core updated to `v1.19.32`.** Fixes: effective MSS now accounts for TCP options, a race in AnyTLS idle-session cleanup, OpenVPN `P_DATA_V1` AEAD additional data, sing-mux half-close, a nil dereference when an H2 connection setup is cancelled, mieru inbound UDP user metadata, EasyTier restart after a silent overlay failure, and HWCap detection on Linux. New: `load-balance` `hash-key` to pin a session on the inbound user, `congestion-controller` option for TUN, and the core's own `mips` userspace stack (its new upstream default). Sloth Clash keeps `gvisor` as its default TUN stack, the one proven on wintun under UDP load; `mips` is now an explicit choice in the TUN settings dialog for those who want to try it.

### Русский

**🐧 Linux: вспомогательный сервис и режим TUN теперь реально работают**
- До сих пор Linux-сборка запускала ядро внутри процесса и с привилегированным помощником не общалась вовсе, так что у TUN не было root-пути, а «Установить сервис» не мог сделать ничего полезного (сообщили с Arch/Garuda, issue #73). Теперь Linux-приложение использует тот же помощник, что и macOS, через unix-сокет: **Установить сервис** запрашивает авторизацию через polkit (`pkexec`), ставит systemd-юнит, до которого может достучаться только группа вашего пользователя, пинует поставляемое ядро по хешу ровно как на других платформах, и приложение гоняет ядро через него. После этого доступен режим TUN; режим Proxy по-прежнему работает и без помощника.
- Нет polkit, или запрос закрыли? Приложение показывает точную команду `sudo …`, которую нужно выполнить один раз; файлы, на которые она указывает, лежат в каталоге данных приложения, а не в `/tmp` (который часто смонтирован no-exec).
- Если сервис установлен, но его сокет не поднялся, вы получите ту же плашку «переустановите сервис», что и на других платформах, вместо голой ошибки подключения.

**📦 Linux AppImage теперь самодостаточный и обновляемый**
- AppImage несёт внутри GTK и WebKitGTK, так что запускается на любом дистрибутиве от Ubuntu 22.04 и новее без установки `webkit2gtk-4.1` (старому он был нужен из системы). В него встроена информация об обновлениях: AppImageUpdate и совместимые инструменты могут забирать новые версии дельтами, плюс AppStream-метаданные для магазинов приложений. Имена ассетов по соглашению AppImage: `SlothClash-x86_64.AppImage` и `SlothClash-aarch64.AppImage` (старые ссылки `SlothClash-linux-*.AppImage` с этого релиза перестают работать). Подано в каталог AppImage.

**🐛 Плашка «переустановите сервис» не появлялась, когда была нужна — исправлено**
- После обновления ядра пользователи macOS видели на Connect голую ошибку `HTTP 503 … does not match any pinned hash` и никакой подсказки, что делать. Приложение уже знало, что это «сервис запинован на прошлое ядро, переустановите», но флаг доходил до плашки только при следующем запуске. Теперь плашка появляется сразу, как только состояние обнаружено: при старте, ещё до нажатия Connect, или сразу после неудачного подключения, с переустановкой в один клик.

**🔧 Запросы подписок теперь называют настоящую версию ядра и приложения**
- `User-Agent` при загрузке подписки стал `clash.meta/v<ядро> SlothClash/<версия>` (например `clash.meta/v1.19.32 SlothClash/0.9.4`) вместо захардкоженного `clash.meta/mihomo; SlothClash/1.0`. Панели, которые выбирают выдаваемые протоколы по версии ядра клиента (mikan, в частности, по ней отдаёт mieru, sudoku, trusttunnel, shadowquic и Hysteria2 Gecko), теперь получают правильный ответ. Префикс `clash.meta/` сохранён намеренно: Marzban и Remnawave по нему выбирают формат clash-meta. Если в сборке нет зашитой версии ядра, UA откатывается на `clash.meta/mihomo SlothClash/<версия>`, а не выдумывает число.

- **Ядро Mihomo обновлено до `v1.19.32`.** Починки: эффективный MSS теперь учитывает TCP-опции, гонка в очистке idle-сессий AnyTLS, AEAD additional data для `P_DATA_V1` в OpenVPN, half-close в sing-mux, nil-разыменование при отмене установки H2-соединения, UDP user metadata для mieru inbound, перезапуск EasyTier после тихого сбоя overlay, определение HWCap на Linux. Новое: `hash-key` у `load-balance` для закрепления сессии за inbound-пользователем, опция `congestion-controller` для TUN, и собственный userspace-стек ядра `mips` (новый дефолт в самом ядре). Sloth Clash оставляет `gvisor` стеком TUN по умолчанию, он проверен на wintun под UDP-нагрузкой; `mips` теперь явный пункт в диалоге настроек TUN для тех, кто хочет попробовать.

## Sloth Clash desktop `0.9.3` — 2026-09-20

> ℹ️ **You may be asked once to reinstall the helper service** after this update. The privileged service only spawns cores whose hash it has pinned, and the core changed — on Windows the installer re-pins it silently, on macOS click the banner and accept the prompt.

### English

**✨ The tray icon now shows what is actually running**
- Requested by users: like the other Clash desktops, the tray icon changes with the live mode instead of always showing the same sloth. Disconnected: plain icon. Connected with the system proxy set: a green dot. TUN mode: a blue ring. The dot-versus-ring difference is deliberate so the two connected states stay distinguishable on monochrome menu bars. Hovering the icon spells it out ("Sloth Clash · TUN mode"). Windows and macOS.
- New Settings → Appearance option **Tray icon**: system default (colorful on Windows, monochrome template on macOS), colorful, or monochrome. Applies within a second, no restart.

**🐛 "Start minimized", "Auto-connect on startup" and "Close to tray" could silently switch themselves back on — fixed**
- Reported by a user: after enabling all of them, turning them off did not stick (only "Launch on startup" did). Those three toggles were stored only in the embedded browser's local storage, which is written to disk on a delay and only flushed on a clean shutdown: a reboot with the app parked in the tray, an update, or a crash could throw the change away. "Launch on startup" lives in the registry, which is why it was the one that survived. All three now live in the app's own settings file and are written the moment you click, like the rest of the backend settings. Existing values are migrated on first launch; nothing to redo.
- Side effect you will notice: with "Start minimized" on, the window no longer flashes on screen for a moment before hiding — the app now starts hidden natively.

- **Mihomo core updated to `v1.19.31`.** Fixes in the core: Hysteria v1 UDP handling restored, Hysteria2 UDP sessions no longer leak when a connection closes, IPv6 URL parsing in XHTTP, a nil-pointer crash in WireGuard initialisation, a VLESS decryption cleanup panic, AmneziaWG v3 `RandomPaddingAddition` / `DisableCookies`, OpenVPN `tls-auth` HMAC digest, DomainSet wildcard matching with overlapping rules, and a batch of "connection not closed after error" leaks across outbounds (DoQ, mKCP, Snell, KCPTun, TUIC). New: EasyTier outbound, `stack: mips` for TUN, `identity-secret` for ZeroTier. Also lower memory use in gVisor and the config converter, and updated Tailscale (1.102.3), Mieru and Sudoku (0.5.0) libraries. Config generation and the runtime pipeline were verified against the new core.
- **Linux: "Install service" now tells the truth.** The Linux build runs the core in-process and does not talk to the privileged helper yet, so the button used to launch an installer without elevation, trigger a stray password prompt from `systemctl` and then fail with a permission error nobody could act on. It now says that the helper service is not wired on Linux yet and that Proxy mode is the supported path, instead of pretending to install something the app would never use. Privileged TUN on Linux is tracked as its own change.

### Русский

**✨ Иконка в трее теперь показывает, что реально работает**
- По просьбе пользователей: как в других Clash-клиентах, иконка в трее меняется вместе с режимом, а не показывает вечно одного и того же ленивца. Отключено: обычная иконка. Подключено с системным прокси: зелёная точка. Режим TUN: синее кольцо. Точка и кольцо различаются формой специально, чтобы два подключённых состояния были различимы и на монохромных строках меню. При наведении подпись говорит прямо («Sloth Clash · Режим TUN»). Windows и macOS.
- Новая опция в Настройки → Внешний вид, **Иконка в трее**: как в системе (цветная на Windows, монохромная template-иконка на macOS), цветная или монохромная. Применяется в течение секунды, без перезапуска.

**🐛 «Запуск свёрнутым», «Авто-подключение при запуске» и «Закрывать в трей» могли молча включаться обратно — исправлено**
- Сообщил пользователь: после включения всех трёх выключить их не получалось (выключался только «Автозапуск»). Эти три тумблера хранились только в локальном хранилище встроенного браузера, которое пишется на диск с задержкой и сбрасывается только при штатном завершении: перезагрузка с приложением в трее, обновление или падение могли выбросить изменение. «Автозапуск» живёт в реестре, поэтому он и выживал. Теперь все три хранятся в собственном файле настроек приложения и записываются в момент клика, как остальные настройки бэкенда. Существующие значения переносятся при первом запуске, ничего переделывать не нужно.
- Побочный эффект, который заметите: при включённом «Запуске свёрнутым» окно больше не мелькает на экране перед тем, как спрятаться, приложение стартует скрытым нативно.

- **Ядро Mihomo обновлено до `v1.19.31`.** Починки в ядре: восстановлена обработка UDP в Hysteria v1, UDP-сессии Hysteria2 больше не текут при закрытии соединения, разбор IPv6-URL в XHTTP, nil-pointer при инициализации WireGuard, паника при очистке VLESS-дешифровки, `RandomPaddingAddition` / `DisableCookies` для AmneziaWG v3, HMAC-дайджест `tls-auth` в OpenVPN, wildcard-матчинг DomainSet при пересекающихся правилах и пачка утечек «соединение не закрыто после ошибки» в outbound'ах (DoQ, mKCP, Snell, KCPTun, TUIC). Новое: outbound EasyTier, `stack: mips` для TUN, `identity-secret` для ZeroTier. Плюс меньше памяти в gVisor и конвертере конфигов, обновлены библиотеки Tailscale (1.102.3), Mieru и Sudoku (0.5.0). Генерация конфига и рантайм-пайплайн проверены на новом ядре.
- **Linux: кнопка «Установить сервис» теперь говорит правду.** Linux-сборка запускает ядро внутри процесса и с привилегированным помощником пока не общается, поэтому кнопка запускала инсталлер без повышения прав, вызывала левый запрос пароля от `systemctl` и падала с ошибкой доступа, с которой нечего было делать. Теперь она сообщает, что сервис на Linux ещё не подключён и поддерживаемый путь — режим Proxy, вместо того чтобы изображать установку того, чем приложение никогда не воспользуется. Привилегированный TUN на Linux заведён отдельным изменением.

## Sloth Clash desktop `0.9.2` — 2026-09-03

> ℹ️ **You may be asked once to reinstall the helper service** after this update. The privileged service only spawns cores whose hash it has pinned, and the core changed — on Windows the installer re-pins it silently, on macOS/Linux click the banner and accept the prompt.

### English

**✨ JavaScript config override — the escape hatch the other editors can't cover**
- A profile can now carry a `function main(config, ctx)` that rewrites its generated configuration before the core sees it. It is for everything the extend-config / proxy-groups / rules editors cannot express, because they are declarative and this is not: rename every node matching a pattern, build one group per country, drop nodes by name, apply a tweak only in TUN mode. Open it from a profile's context menu → **Script (JS)**.
- **Preview before you apply.** The preview runs your script through the real generation pipeline twice — with and without it — and shows a side-by-side diff of the two configs plus anything you `console.log`. It writes nothing and does not touch the running connection, so it is safe to press while connected.
- **A broken script can never break your VPN.** Syntax error, thrown exception, endless loop, a value that cannot be written to the config — the script's output is discarded, the configuration is generated exactly as it would have been without a script, and the reason (with line and column) is shown in the editor and badged on the profile. Connecting still works.
- **A script cannot cut the app off from its own core.** The proxy port, the controller endpoint and its secret, and the corporate-VPN split are re-applied after your script runs. Everything else — DNS, TUN, sniffer, rules, proxies, groups — is yours.
- Scripts run in a sandboxed interpreter with no filesystem, network, process or timer access, a fresh state on every run, a 3-second limit and a bounded output buffer. A script can only ever come from your own editor: a subscription, a provider header, a share link or an imported profile can never set one. Full API reference: `docs/SCRIPT_OVERRIDE.md`.

**🐛 Sites felt slower than they should — dead IPv6 addresses handed to apps, fixed**
- On profiles whose TUN section excludes the private IPv6 range (`fc00::/7` — a very common default), the IPv6 addresses we handed out for every domain had no route into the tunnel. Apps still tried them first: the browser burned a full connection timeout on the IPv6 attempt of every dual-stack site before falling back to IPv4, which showed up as pages (YouTube, Google Fonts and friends) taking seconds to pull assets, with nothing in the logs. Measured: `curl -6` hung for 21 s where `curl -4` finished in 0.27 s. We now drop the IPv6 fake-address pool whenever the profile's own routing rules would leave it unreachable, so apps go straight to the working path. IPv6 itself stays enabled and still travels inside the tunnel — nothing leaks.

**🐛 A broken `dns:` section in a hand-edited profile was silently swallowed**
- If a profile's DNS section was malformed (a list where a mapping belongs, typically from a hand-edited merge template), the pre-launch check quietly replaced it with defaults instead of telling you the core had rejected it. The real error is now surfaced.

- **Mihomo core updated to `v1.19.30`.** Brings a security fix in the core's Go TLS stack (CVE-2026-56862) and a TUN fix where hijacked DNS replies could be sent zero-filled or stale. New protocol coverage lands with it: ZeroTier outbound, AmneziaWG 3.0/3.1, an `ip-stack` option for WireGuard/OpenVPN/MASQUE/ZeroTier, H2C and QUICv2 sniffing, `handshake-timeout` for Hysteria2, `client-metadata` for AnyTLS and `rate-limit` for the restls listener. Config generation and the runtime pipeline were verified against the new core.

### Русский

**✨ JavaScript-переопределение конфига — то, чего не могут остальные редакторы**
- В профиль теперь можно положить `function main(config, ctx)`, которая переписывает сгенерированный конфиг до того, как его увидит ядро. Это для всего, что нельзя выразить редакторами extend-config / прокси-групп / правил: они декларативные, а тут — логика. Переименовать все ноды по маске, собрать группу на каждую страну, выкинуть ноды по имени, применить твик только в TUN-режиме. Открывается из контекстного меню профиля → **Скрипт (JS)**.
- **Превью до применения.** Превью прогоняет ваш скрипт через настоящий пайплайн генерации дважды — со скриптом и без — и показывает дифф двух конфигов бок о бок плюс всё, что вы вывели через `console.log`. Ничего не пишет и не трогает активное подключение, так что жать можно прямо на связи.
- **Сломанный скрипт не может сломать вам VPN.** Синтаксическая ошибка, исключение, бесконечный цикл, значение, которое нельзя записать в конфиг — результат скрипта отбрасывается, конфиг генерируется ровно так, как если бы скрипта не было, а причина (со строкой и колонкой) показывается в редакторе и бейджем на профиле. Подключение работает.
- **Скрипт не может отрезать приложение от собственного ядра.** Порт прокси, адрес контроллера с секретом и корпоративный VPN-сплит переутверждаются после вашего скрипта. Всё остальное — DNS, TUN, сниффер, правила, прокси, группы — ваше.
- Скрипты выполняются в песочнице без доступа к файлам, сети, процессам и таймерам, с чистым состоянием на каждый запуск, лимитом в 3 секунды и ограниченным буфером вывода. Скрипт может появиться только из вашего собственного редактора: подписка, заголовок провайдера, share-ссылка или импорт профиля выставить его не могут. Полное описание API: `docs/SCRIPT_OVERRIDE.md`.

**🐛 Сайты грузились медленнее, чем должны — приложениям выдавались «мёртвые» IPv6-адреса, исправлено**
- Если в TUN-секции профиля исключён приватный диапазон IPv6 (`fc00::/7` — очень частый дефолт), то IPv6-адреса, которые мы выдавали на каждый домен, не имели маршрута в туннель. Приложения всё равно пробовали их первыми: браузер тратил полный таймаут соединения на IPv6-попытку для каждого dual-stack сайта, прежде чем откатиться на IPv4 — отсюда «страницы (YouTube, Google Fonts и т.п.) секундами тянут ресурсы», причём в логах чисто. Замерено: `curl -6` висел 21 с там, где `curl -4` отрабатывал за 0.27 с. Теперь пул фейковых IPv6-адресов убирается, если правила маршрутизации самого профиля делают его недостижимым, и приложения сразу идут рабочим путём. Сам IPv6 остаётся включённым и по-прежнему идёт внутри туннеля — утечки нет.

**🐛 Сломанная секция `dns:` в отредактированном вручную профиле молча проглатывалась**
- Если DNS-секция профиля была битой (список там, где ожидается словарь — обычно из ручного merge-шаблона), предстартовая проверка тихо подменяла её дефолтами вместо того, чтобы показать, что ядро конфиг отвергло. Теперь настоящая ошибка доходит до пользователя.

- **Ядро Mihomo обновлено до `v1.19.30`.** Приносит фикс безопасности в Go-стеке TLS внутри ядра (CVE-2026-56862) и починку TUN, где перехваченные DNS-ответы могли уходить пустыми (забитыми нулями) или устаревшими. Вместе с ним — поддержка новых протоколов: outbound ZeroTier, AmneziaWG 3.0/3.1, опция `ip-stack` для WireGuard/OpenVPN/MASQUE/ZeroTier, сниффинг H2C и QUICv2, `handshake-timeout` для Hysteria2, `client-metadata` для AnyTLS и `rate-limit` для listener restls. Генерация конфига и рантайм-пайплайн проверены на новом ядре.

## Sloth Clash desktop `0.9.1` — 2026-08-09

### English

**🐛 Auto-connect on startup could hang on "connecting" — fixed**
- With **Auto-connect on startup** enabled, the connection could get stuck on "connecting" after launch. A background startup task claimed a connect "generation" *after* the auto-connect had already fired, which aborted the auto-connect's attempt and left the status hanging. The startup ordering is fixed so auto-connect — and a fast manual Connect — can no longer be superseded that way, and auto-connect now waits for the background boot to settle before firing and retries only on a real failure. (Auto-connect is off by default; only users who enabled it were affected.)

### Русский

**🐛 Авто-подключение при запуске могло виснуть на «подключении» — исправлено**
- При включённом **Авто-подключении при запуске** соединение могло застрять на «подключении» после запуска. Фоновая стартовая задача забирала connect-«поколение» уже *после* того, как авто-коннект выстрелил, из-за чего его попытку обрывало, а статус зависал. Порядок старта исправлен — авто-коннект (и быстрый ручной Connect) больше нельзя так перебить; авто-коннект дожидается оседания фонового boot перед выстрелом и ретраит только при реальной ошибке. (По умолчанию авто-подключение выключено — задело только тех, кто его включил.)

## Sloth Clash desktop `0.9.0` — 2026-08-09

> ⚠️ **After updating you'll be asked once to reinstall the helper service** (this release needs helper service **2.5.0**, which powers the new Corporate VPN and the latest fixes). Click the banner, accept the UAC prompt — it won't come back.

### English

**🏢 Corporate VPN (OpenConnect) alongside your tunnel — new**
- A new opt-in **Corporate VPN** tab runs a corporate SSL-VPN (Cisco AnyConnect protocol, via bundled OpenConnect) at the same time as your regular tunnel — split-tunnel: your company's subnets go through the corporate VPN, everything else keeps flowing through SlothClash. Dead-simple login (server + username), remembers your server and username (never the password), and trusts the gateway certificate once. Works on **Windows** (bundled TAP driver, installed on demand) and **macOS**. Turn it on in Settings → Experimental.

**🛡️ IPv6 leak closed**
- With TUN active, blocked sites could still leak over your real IPv6 connection — the tunnel only captured IPv4, so a site could quietly load over IPv6 outside the VPN (invisible until your network actually had working IPv6). IPv6 is now routed through the tunnel by default, so nothing leaks. You can still turn it off in Settings → Connection ("Enable IPv6") if your network's IPv6 is broken.

**🚀 Auto-connect on startup (opt-in) — reliable on a cold boot**
- A new **"Auto-connect on startup"** switch brings the VPN up automatically when the app launches. On a cold boot it now waits for the privileged helper service to be ready and retries, instead of firing once too early and silently not connecting ("launched but the adapter never came up").

**🐛 Switching Proxy ↔ TUN no longer strands you**
- If applying a traffic-mode switch to the running core fails, the app now rolls back to the previous mode (and restores the system proxy) instead of leaving you with no working connection.

**🩹 Clearer TUN adapter errors**
- When the TUN adapter can't be created, the message now matches what actually happened — e.g. if the helper service is too old to clear a leftover adapter, it points you to the "Update service" banner instead of promising a fix that can't run.

**🔒 Lock the proxy port**
- The local mixed-port is random by default (a fresh free port each start, which avoids collisions but changes on reconnect / subscription switch). New **"Lock proxy port"** switch in Settings → Connection pins it to a fixed value, so apps you point at `127.0.0.1:<port>` manually keep working. If the pinned port is busy, we fall back to a random one for that session and note it in diagnostics.

**🔁 Rule toggles apply to live traffic immediately**
- Enabling/disabling a rule (or editing rules) now closes existing connections after the reload, so the change takes effect on already-open sockets (e.g. a browser's) instead of only new ones — no more toggling the VPN off and on to make it stick.

**🎨 Proxy group icons**
- Proxy groups now show the `icon` from your subscription (as many providers set) next to the group name. Broken image URLs are hidden gracefully; emoji icons are supported too.

**🐛 Rules can target a proxy node directly**
- A rule whose policy is an individual proxy (not a group), e.g. `IP-CIDR,…,HK-FL-Mieru`, no longer fails validation with *"references unknown policy"*. mihomo accepts it, so we do too now.

**🐛 First Connect after launch is reliable**
- Fixed a startup race where the first Connect could race the background core warm-up and show green while traffic didn't route (a reconnect fixed it). Connect now waits for the warm-up to settle and the warm-up steps aside once you hit Connect.

**🛡️ A crash in one screen no longer blanks the whole app**
- Each screen is wrapped in an error boundary: if a page hits a render error, it shows a recoverable message (with a copyable error and a reload button) while the sidebar stays usable, instead of leaving a blank window.

**🐛 Update button on macOS/Linux opens the release page**
- The "update available" action on non-Windows no longer tries to download the Windows installer (on an Apple-silicon Mac it was grabbing the arm64 Windows `.exe`); it now opens the release page, where the right build lives. Direct download+install stays Windows-only.

### Русский

> ⚠️ **После обновления один раз попросит переустановить вспомогательный сервис** (этому релизу нужен сервис **2.5.0** — он питает новый Корпоративный VPN и свежие фиксы). Нажми баннер, прими запрос UAC — больше не появится.

**🏢 Корпоративный VPN (OpenConnect) рядом с твоим туннелем — новое**
- Новая опциональная вкладка **Корпоративный VPN** поднимает корпоративный SSL-VPN (протокол Cisco AnyConnect, через встроенный OpenConnect) одновременно с обычным туннелем — split-tunnel: подсети твоей компании идут через корпоративный VPN, всё остальное продолжает течь через SlothClash. Простой вход (сервер + логин), запоминает сервер и логин (пароль — никогда) и один раз доверяет сертификату шлюза. Работает на **Windows** (встроенный TAP-драйвер ставится по требованию) и **macOS**. Включается в Настройки → Экспериментальное.

**🛡️ Закрыта утечка IPv6**
- При активном TUN заблокированные сайты могли утекать через твой реальный IPv6 — туннель захватывал только IPv4, и сайт мог тихо открыться по IPv6 мимо VPN (незаметно, пока в сети реально не появлялся рабочий IPv6). Теперь IPv6 заворачивается в туннель по умолчанию — утечки нет. Если IPv6 в твоей сети сломан, можно выключить в Настройки → Подключение («Включить IPv6»).

**🚀 Авто-подключение при запуске (опция) — надёжно на холодном старте**
- Новый переключатель **«Авто-подключение при запуске»** сам поднимает VPN при старте приложения. На холодном boot теперь дожидается готовности привилегированного сервиса и ретраит, вместо одной слишком ранней попытки, которая молча не подключалась («запустился, но адаптер не поднялся»).

**🐛 Переключение Proxy ↔ TUN больше не оставляет без связи**
- Если применение смены режима к работающему ядру падает, приложение теперь откатывается к прежнему режиму (и восстанавливает системный прокси), вместо того чтобы оставить тебя без рабочего соединения.

**🩹 Понятные ошибки TUN-адаптера**
- Когда TUN-адаптер не удаётся создать, сообщение теперь соответствует тому, что реально произошло — например, если сервис слишком старый, чтобы убрать зависший адаптер, оно указывает на баннер «Обновить сервис», а не обещает починку, которая не может отработать.

**🔒 Фиксация порта прокси**
- Локальный mixed-port по умолчанию случайный (свежий свободный порт на каждый старт — это избегает конфликтов, но меняется при переподключении / смене подписки). Новый переключатель **«Фиксировать порт прокси»** в Настройки → Подключение закрепляет его, чтобы приложения, которым ты вручную указал `127.0.0.1:<порт>`, продолжали работать. Если порт занят — на эту сессию берём случайный и пишем это в диагностику.

**🔁 Переключение правил применяется к живому трафику сразу**
- Включение/выключение правила (и правки правил) теперь сбрасывает существующие соединения после reload — изменение применяется к уже открытым сокетам (например, браузера), а не только к новым. Больше не нужно дёргать VPN off/on.

**🎨 Иконки proxy-групп**
- У групп прокси теперь показывается `icon` из твоей подписки (как ставят многие провайдеры) рядом с именем группы. Битые ссылки на картинку скрываются, emoji-иконки тоже поддерживаются.

**🐛 Правило может целить прямо в ноду**
- Правило, чья политика — отдельная прокси (а не группа), например `IP-CIDR,…,HK-FL-Mieru`, больше не падает на валидации с *«references unknown policy»*. mihomo это принимает — теперь и мы.

**🐛 Первый Connect после запуска надёжен**
- Починена гонка на старте, из-за которой первый Connect мог наложиться на фоновый прогрев ядра и показать зелёный, хотя трафик не шёл (лечилось реконнектом). Теперь Connect дожидается прогрева, а прогрев уступает, как только нажали Connect.

**🛡️ Краш одного экрана больше не гасит всё приложение**
- Каждый экран обёрнут в error boundary: если страница падает на отрисовке, показывается восстановимое сообщение (с копируемой ошибкой и кнопкой перезагрузки), а сайдбар остаётся рабочим — вместо пустого окна.

**🐛 Кнопка обновления на macOS/Linux открывает страницу релиза**
- Действие «доступно обновление» на не-Windows больше не пытается качать Windows-инсталлятор (на Mac с Apple-silicon оно тянуло arm64 Windows `.exe`); теперь открывает страницу релиза, где лежит правильная сборка. Прямая загрузка+установка остаётся только для Windows.

## Sloth Clash desktop `0.8.1` — 2026-07-29

> ⚠️ **After updating you'll be asked once to reinstall the helper service** (requires helper service **2.4.2+**, which powers the TUN recovery below). Click the banner, accept the UAC prompt — it won't come back.

### English

**🛠️ TUN "Access was denied creating the TUN adapter" — fixed for good**
A force-killed core (an in-app update, a crash, Task-Manager) never deleted its wintun adapter, and the leftover registered adapter made every later connect fail with *"access is denied"* — a state that survived **both a reboot and a service reinstall**, because a registered network device is untouched by either. Now:
- 🧹 The privileged service can force-remove a stale wintun adapter (new `DELETE /tun/remove`) — the one thing the unprivileged app could never do itself.
- 🔁 On a failed connect with that signature, the app removes the leftover adapter and retries automatically — no more manual Device Manager surgery.
- 🚀 After an unclean previous exit, any leftover adapter is cleared at startup, before the first connect.
- 🏷️ The Windows TUN adapter now has a stable name (`SlothClash`) instead of the generic `Meta`, so a fresh adapter never collides with a stale one or a co-installed Clash client. A subscription- or user-set device name still wins; macOS/Linux are unchanged.

**✅ Rules — enable/disable individual rules from the dashboard**
- A checkbox on every row in the Rules table. Turn a rule off and it applies **live** (no manual reconnect) and stays listed so you can turn it back on.
- Works for **both** subscription rules and your own custom ones. A rule-set toggles as a whole.

**🌐 Proxies — reveal hidden groups**
- Proxy groups the subscription marks as `hidden` are collapsed by default. A **"Show hidden"** toggle in the Proxies header reveals them (badged), and only appears when there's something to reveal.

**🔒 Security & dependencies**
- Production dependency audit is now **clean** — patched/removed the flagged packages (js-yaml, dompurify; dropped an unused react-router) and refreshed dependencies within their version ranges.

### Русский

**🛠️ Окончательно починен TUN «Access was denied creating the TUN adapter»**
Принудительно убитое ядро (внутренний апдейт, краш, Диспетчер задач) не удаляло свой wintun-адаптер, и оставшийся зарегистрированный адаптер валил каждый следующий коннект ошибкой *«access is denied»* — состояние переживало **и перезагрузку, и переустановку службы**, потому что зарегистрированное сетевое устройство ни то ни другое не трогает. Теперь:
- 🧹 Привилегированная служба умеет принудительно снести застрявший wintun-адаптер (новый `DELETE /tun/remove`) — ровно то, чего приложение без прав админа сделать не могло.
- 🔁 При неудачном коннекте с этой сигнатурой приложение само сносит адаптер и повторяет попытку — больше никакой ручной возни в Диспетчере устройств.
- 🚀 После нечистого прошлого выхода оставшийся адаптер вычищается при старте, до первого коннекта.
- 🏷️ У TUN-адаптера на Windows теперь стабильное имя (`SlothClash`) вместо общего `Meta` — новый адаптер не конфликтует со старым или с рядом стоящим Clash-клиентом. Имя из подписки или настроек по-прежнему в приоритете; macOS/Linux без изменений.

**✅ Правила — включение/выключение отдельных правил в дешборде**
- Галочка на каждой строке таблицы Rules. Выключаешь правило — применяется **на лету** (без ручного переподключения), и оно остаётся в списке, чтобы включить обратно.
- Работает **и** для подписочных правил, **и** для твоих ручных. Rule-set переключается целиком.

**🌐 Прокси — показ скрытых групп**
- Группы, помеченные в подписке как `hidden`, по умолчанию скрыты. Тумблер **«Показать скрытые»** в шапке Proxies их раскрывает (с бейджем) и появляется, только если есть что показывать.

**🔒 Безопасность и зависимости**
- Прод-аудит зависимостей теперь **чист** — пропатчены/удалены отмеченные пакеты (js-yaml, dompurify; выпилен неиспользуемый react-router), зависимости обновлены в рамках версий.

## Sloth Clash desktop `0.8.0` — 2026-07-19

> ⚠️ **After updating you will be asked once to reinstall the helper service.** This release moves the service binary out of a temporary folder into an admin-only location next to the app — a security fix (below). Click the button on the banner, accept the UAC prompt, and it will not come back.

### English

- **Security: the helper service no longer runs from a temporary folder.** The privileged service (running as SYSTEM/root) was registered from a per-user temp directory, so a non-admin user could replace that binary while the service was stopped and get code execution as SYSTEM. It is now copied into an admin-only location — `%ProgramFiles%\Nemu-x\Sloth Clash\service` on Windows, `/usr/local/lib/sloth-clash` on Linux (macOS already used `/Library/PrivilegedHelperTools`) — and the service is registered against *that* path. Requires helper service **2.4.0+**. The installer also re-pins the service in place on upgrade, and both "reinstall service" conditions now surface an actionable banner instead of a raw error.
- **Operator branding.** Providers can brand the app through HTTP response headers on the subscription (`X-Brand-Desktop-*`): name, logo, accent colour, greeting and their links. A button in the Home header opens an operator dialog with subscription **traffic and expiry**, **device slots**, provider links, and a one-click **"copy info for support"** block. Providers can also hide non-critical UI (Global mode, Proxy mode, local configs, Advanced). Full protocol: [wiki → Branding](https://github.com/Nemu-x/SlothClash/wiki/Branding).
- **Custom accent colour.** Pick any colour by hex in Settings → Appearance. A contrast guard keeps it readable in both themes, and a user-chosen accent always wins over a provider's.
- **The Connection settings actually work now.** "Allow LAN binding", "Enable IPv6 DNS" and "Smart DNS fallback" were inert placeholders; they now drive `allow-lan` (rewriting a loopback `bind-address` so LAN access really works), `dns.ipv6` and `dns.respect-rules`.
- **IPv6 resolution under TUN fixed.** Fake-IP mode ran with IPv6 enabled but no IPv6 fake-IP pool, so AAAA lookups never resolved. Added `fake-ip-range6` to both config paths.
- **Suspend/resume detection fixed.** The resume check compared monotonic time, which does not advance while the machine sleeps — so the post-wake TUN repair never ran ("closed the lid, opened it, no internet"). It now measures the wall clock.
- **Interface scale fixed.** Below 100% the UI no longer leaves an empty band at the bottom; above 100% it no longer overflows the window.
- **Mihomo core updated to `v1.19.29`.**
- **UI polish.** The status banner is dismissable and auto-retires instead of hanging forever and raising a false warning badge on Home; "update available" is now a labelled accent pill; the helper service version is always visible in Settings → Info.

### Русский

- **Безопасность: служба-помощник больше не запускается из временной папки.** Привилегированная служба (работает как SYSTEM/root) регистрировалась из пользовательской temp-папки, поэтому пользователь без прав администратора мог подменить этот файл, пока служба остановлена, и получить выполнение кода от SYSTEM. Теперь бинарник копируется в папку, доступную на запись только администратору — `%ProgramFiles%\Nemu-x\Sloth Clash\service` на Windows, `/usr/local/lib/sloth-clash` на Linux (на macOS уже использовалась `/Library/PrivilegedHelperTools`) — и служба регистрируется именно на этот путь. Требуется служба **2.4.0+**. Установщик к тому же обновляет привязку службы прямо при апгрейде, а оба случая «переустановите службу» теперь показывают понятный баннер вместо сырой ошибки.
- **Брендинг оператора.** Провайдер может забрендировать приложение HTTP-заголовками ответа на подписку (`X-Brand-Desktop-*`): название, логотип, акцентный цвет, приветствие и свои ссылки. Кнопка в шапке главного экрана открывает окно оператора с **трафиком и сроком** подписки, **слотами устройств**, ссылками и блоком **«скопировать для поддержки»** в один клик. Также можно скрыть некритичные элементы интерфейса (режим Global, режим Proxy, локальные конфиги, Advanced). Полный протокол: [вики → Брендинг](https://github.com/Nemu-x/SlothClash/wiki/Branding-ru).
- **Свой акцентный цвет.** Любой цвет по hex в Настройки → Внешний вид. Контраст-гард держит его читаемым в обеих темах, а выбор пользователя всегда важнее цвета провайдера.
- **Настройки соединения наконец работают.** «Allow LAN binding», «Enable IPv6 DNS» и «Smart DNS fallback» были неработающими заглушками; теперь они управляют `allow-lan` (с переписыванием loopback-адреса в `bind-address`, иначе доступ из сети не заработал бы), `dns.ipv6` и `dns.respect-rules`.
- **Починен IPv6-резолвинг под TUN.** Режим fake-ip работал с включённым IPv6, но без пула fake-IP для IPv6 — AAAA-запросы не резолвились никогда. Добавлен `fake-ip-range6` в оба пути генерации конфига.
- **Починен детект выхода из сна.** Проверка пробуждения сравнивала монотонное время, которое во время сна не идёт, поэтому починка TUN после пробуждения не запускалась («закрыл ноут, открыл — интернета нет»). Теперь измеряется по стенным часам.
- **Починен масштаб интерфейса.** При масштабе меньше 100% снизу больше не остаётся пустой полосы, при большем — интерфейс не вылезает за окно.
- **Ядро Mihomo обновлено до `v1.19.29`.**
- **Полировка интерфейса.** Плашка статуса закрывается и сама исчезает вместо того, чтобы висеть вечно и поднимать ложный значок предупреждения на главной; «update available» стал акцентной пилюлей с подписью; версия службы-помощника всегда видна в Настройки → Информация.

## Sloth Clash desktop `0.7.0` — 2026-07-14

### English

- **Helper service version handshake.** The app knows which service version it needs and shows an app-wide banner when the installed one is older, instead of failing in confusing ways. The embedded Mihomo core is pinned by SHA-256 and that pin is handed to the installer, so the service only ever spawns a core whose bytes match.
- **Robustness pass (post-audit).** Background goroutines are panic-guarded, persist errors are logged instead of swallowed, `profileID` is validated before use in paths, the reconnect loop is capped against livelock, and a top-level ErrorBoundary plus a global rejection handler keep a render error from blanking the window.
- **Fixed a WebView2 memory leak** caused by an infinite update-state invalidation loop on the Settings screen.
- **DNS defaults aligned with clash-verge-rev:** `respect-rules` off, `dns.ipv6` following the top-level flag, and a plain-UDP resolver alongside DoH/DoT so DNS survives networks that block encrypted DNS ports.
- **Debug log rotation now actually runs** (it was dead code).
- **Country flag in the Connections node pill.**

### Русский

- **Согласование версии службы-помощника.** Приложение знает, какая версия службы ему нужна, и показывает баннер на весь экран, если установлена более старая — вместо непонятных сбоев. Встроенное ядро Mihomo привязано по SHA-256, и эта привязка передаётся установщику, поэтому служба запускает только то ядро, чьи байты совпадают.
- **Проход по надёжности (после аудита).** Фоновые горутины защищены от паник, ошибки сохранения логируются, а не проглатываются, `profileID` проверяется перед использованием в путях, цикл переподключения ограничен от livelock, а ErrorBoundary верхнего уровня и глобальный обработчик отклонённых промисов не дают ошибке рендера обнулить окно.
- **Исправлена утечка памяти WebView2**, вызванная бесконечным циклом инвалидации состояния обновлений на экране настроек.
- **Дефолты DNS выровнены с clash-verge-rev:** `respect-rules` выключен, `dns.ipv6` следует за верхнеуровневым флагом, и обычный UDP-резолвер рядом с DoH/DoT, чтобы DNS работал в сетях, блокирующих порты шифрованного DNS.
- **Ротация debug-логов теперь действительно работает** (была мёртвым кодом).
- **Флаг страны в плашке ноды на экране «Соединения».**

## Sloth Clash desktop `0.6.0` — 2026-06-06

### English

- **Mihomo core pinned to `v1.19.26`.** The build no longer resolves the upstream `latest` tag at prebuild time — the core version is now an explicit, reproducible pin (`META_VERSION_PINNED` in `scripts/prebuild.mjs`), bumpable in one line and overridable per-build via `MIHOMO_CORE_VERSION`. Updated the embedded sidecar from v1.19.25 to v1.19.26; config/runtime tests pass against the new core.
- **Security: frontend dependency vulnerabilities cleared.** Bumped `react-router` to 7.17.0 and pinned patched `dompurify` (3.4.8, via override since `monaco-editor` bundles a vulnerable build) and `js-cookie` (3.0.8). `pnpm audit --prod` now reports no known vulnerabilities (was 3 high + 9 moderate).
- **Import local configs & share links.** The Add-profile dialog gained a **Paste / File** mode: import a local mihomo/Clash `config.yaml`, or paste/load `vless://`, `vmess://`, `ss://`, `trojan://`, `hysteria2://`, `tuic://` links — a single link, a newline list, or a base64 subscription envelope — converted to a runnable config on import (with a live "Clash YAML / N share links" detection hint). Subscription URLs that return a share-link list now work too.
- **Signed, fail-closed in-app updates.** Releases are signed with a project minisign key and verified in-app (pure-Go ed25519) before anything launches — unsigned or tampered updates are refused by default. Added a download **progress bar**, a **"What's new"** changelog from the release notes, and an **Automatic updates** toggle in Settings. Windows updates in place; macOS/Linux open the release page. Closes audit findings F1/F8. See `docs/UPDATES.md`.

### Русский

- **Ядро Mihomo запинено на `v1.19.26`.** Сборка больше не резолвит апстрим-тег `latest` на этапе prebuild — версия ядра теперь явный, воспроизводимый пин (`META_VERSION_PINNED` в `scripts/prebuild.mjs`), меняется одной строкой и переопределяется на сборку через `MIHOMO_CORE_VERSION`. Встроенный sidecar обновлён с v1.19.25 до v1.19.26; тесты config/runtime проходят на новом ядре.
- **Безопасность: устранены уязвимости фронт-зависимостей.** Поднят `react-router` до 7.17.0, запинены пропатченные `dompurify` (3.4.8, через override — `monaco-editor` тянет уязвимую сборку) и `js-cookie` (3.0.8). `pnpm audit --prod` теперь не находит уязвимостей (было 3 high + 9 moderate).
- **Импорт локальных конфигов и share-ссылок.** В диалоге добавления профиля появился режим **Paste / File**: можно импортировать локальный `config.yaml` (mihomo/Clash) или вставить/загрузить ссылки `vless://`, `vmess://`, `ss://`, `trojan://`, `hysteria2://`, `tuic://` — одну, списком по строкам или base64-обёрткой подписки — с конвертацией в рабочий конфиг при импорте (и живой подсказкой «Clash YAML / N ссылок»). Подписки, отдающие список ссылок, теперь тоже работают.
- **Подписанные fail-closed авто-обновления.** Релизы подписываются проектным minisign-ключом и проверяются в приложении (чистый Go, ed25519) до запуска чего-либо — неподписанные или подменённые обновления по умолчанию отклоняются. Добавлены **прогресс-бар** загрузки, чейнджлог **«Что нового»** из release notes и тоггл **Автообновление** в Настройках. Windows обновляется на месте; macOS/Linux открывают страницу релиза. Закрывает находки аудита F1/F8. См. `docs/UPDATES.md`.

### 中文

- **Mihomo 内核固定为 `v1.19.26`。** 构建不再在 prebuild 阶段解析上游 `latest` 标签——内核版本现为显式、可复现的固定值（`scripts/prebuild.mjs` 中的 `META_VERSION_PINNED`），可一行修改，并可通过 `MIHOMO_CORE_VERSION` 按次构建覆盖。内置 sidecar 从 v1.19.25 更新到 v1.19.26；config/runtime 测试在新内核上通过。
- **安全：已清除前端依赖漏洞。** 将 `react-router` 升级到 7.17.0，并固定已修复的 `dompurify`（3.4.8，因 `monaco-editor` 捆绑了存在漏洞的版本，故用 override）与 `js-cookie`（3.0.8）。`pnpm audit --prod` 现已无已知漏洞（此前为 3 高 + 9 中）。
- **导入本地配置与分享链接。** 添加配置文件对话框新增 **Paste / File** 模式：可导入本地 mihomo/Clash `config.yaml`，或粘贴/加载 `vless://`、`vmess://`、`ss://`、`trojan://`、`hysteria2://`、`tuic://` 链接——单条、按行列表或 base64 订阅封装——导入时转换为可运行配置（并实时提示「Clash YAML / N 条链接」）。返回链接列表的订阅 URL 现在也可用。
- **签名且 fail-closed 的应用内更新。** 发布使用项目 minisign 密钥签名，并在启动任何程序前于应用内校验（纯 Go ed25519）——未签名或被篡改的更新默认被拒绝。新增下载**进度条**、来自 release notes 的**「更新内容」**变更日志，以及设置中的**自动更新**开关。Windows 就地更新；macOS/Linux 打开发布页。关闭审计 F1/F8。详见 `docs/UPDATES.md`。

## Sloth Clash desktop `0.3.1` — 2026-04-30

### English

- **pnpm / Wails frontend:** monorepo `pnpm-workspace.yaml` (root + `apps/sloth-clash-desktop/frontend`), removed nested `frontend/pnpm-lock.yaml`, aligned desktop frontend deps with the root stack (React 19 / Vite 8 / TypeScript 6). The required-test gate runs `tsc` from the repo root so a single `pnpm install` is enough on fresh clones.
- **Windows NSIS installer:** fixed inverted `taskkill` / `DetailPrint` messages, removed the extra “you may need to close the app” prompt before install, unified `tasklist` on `${PRODUCT_EXECUTABLE}`, clarified the “still running” abort text.
- **Home UX:** while connected, the main button and “protected” row stay **green** unless `connection.health` is `broken`; warming/degraded no longer show “partial protection”, long “configuring…”, or “TUN — limited” for typical users (degraded/broken hints remain available via the home alert tooltip where applicable).
- **Desktop (Go):** connections overview API, rule-provider refresh API, proxy latency API, runtime supervisor and related lifecycle / system-proxy / tray / state / subscription / profile plumbing (see git history on this branch for file-level detail).

### Русский

- **pnpm / Wails frontend:** добавлен `pnpm-workspace.yaml` (корень + `apps/sloth-clash-desktop/frontend`), удалён вложенный `frontend/pnpm-lock.yaml`, зависимости десктопного фронта выровнены с корнем (React 19 / Vite 8 / TypeScript 6). Обязательный тест запускает `tsc` из корня — на чистом клоне достаточно одного `pnpm install`.
- **Установщик Windows (NSIS):** исправлены перепутанные сообщения после `taskkill`, убран лишний `MessageBox` перед установкой, `tasklist` унифицирован по имени exe из `${PRODUCT_EXECUTABLE}`, уточнён текст при «процесс всё ещё запущен».
- **Главный экран:** при `connected` кнопка и блок «защищено» остаются **зелёными**, пока здоровье не `broken`; состояния warming/degraded больше не показывают «частичную защиту», долгое «настраиваем…» и «TUN — ограничено» для обычного пользователя (подсказки degraded/broken по-прежнему могут быть в тултипе предупреждения на главной).
- **Десктоп (Go):** API обзора соединений, обновления rule-provider, задержки прокси, супервизор рантайма и сопутствующие правки lifecycle / system proxy / трей / state / subscription / profiles (детали — по коммитам в ветке).

### 中文

- **pnpm / Wails 前端：** 增加 `pnpm-workspace.yaml`（根目录与 `apps/sloth-clash-desktop/frontend`），移除嵌套的 `frontend/pnpm-lock.yaml`，桌面前端依赖与根项目对齐（React 19 / Vite 8 / TypeScript 6）。必选测试从仓库根运行 `tsc`，全新克隆只需一次 `pnpm install`。
- **Windows NSIS 安装包：** 修正 `taskkill` 与日志文案颠倒、去掉安装前多余提示、`tasklist` 统一使用 `${PRODUCT_EXECUTABLE}` 对应的 exe 名。
- **首页体验：** `connected` 时主按钮与“已保护”区域在非 `broken` 时保持绿色；warming/degraded 不再对普通用户显示“部分保护 / 正在配置 / TUN 受限”等字样（必要时仍可在首页警告气泡的提示里查看）。
- **桌面 Go：** 连接列表、规则提供者刷新、代理延迟 API、运行时监督器及相关生命周期与系统代理/托盘/状态/订阅/配置逻辑（详见本分支提交记录）。

## Sloth Clash desktop `0.3.0` — 2026-04-25

### English

- Reworked the core lifecycle around a long-lived-core model: Mihomo now runs as a persistent background process tied to the active profile. First Connect after app launch pays the cold-start cost; subsequent Connect / Disconnect / traffic-mode flips / subscription refreshes / template saves are ~instant and no longer churn the wintun / utun adapter.
- Removed the progressive "wait for Meta TUN adapter" retry loop that restarted Mihomo up to three times on Windows — it was fighting Mihomo's own internal wintun retries and made cold-start 3–6x slower. Mihomo now owns TUN bring-up end-to-end.
- Fixed the 8-second wintun re-init / reconnect regression on Windows. Runtime YAML now carries the real TUN intent (`tun.enable: true` on TUN Connect, `false` otherwise), and runtime changes are pushed as full `PUT /configs?path=<abs>&force=true` reloads instead of toggling TUN via `PATCH /configs`. The wintun / utun adapter is no longer torn down on every Connect, Disconnect, traffic-mode flip, subscription refresh or template save — Mihomo's own retry owns the adapter lifecycle end-to-end.
- Unified runtime updates through a single entry point `applyRuntimeConfig(profile, traffic, enableTun)`. `Connect`, `Disconnect`, `SetTrafficMode`, profile YAML saves, Extend Config / Rules / Proxy Groups template saves, and periodic subscription refreshes all go through the same regenerate → PUT reload path.
- DNS fake-ip overlay (`dns.enable`, `dns.enhanced-mode=fake-ip`, `dns.fake-ip-range=198.18.0.1/16`, DNS hijack rules) is now only injected when `tun.enable: true`. Proxy-only mode no longer carries TUN-specific DNS.
- `PATCH /configs tun.enable=false` is kept for one case only: the pre-shutdown graceful-teardown path on macOS / Windows, right before Mihomo is killed, so the utun / wintun adapter unwinds cleanly (closes a long-standing race where the adapter could stay "stuck on" after the GUI exited).
- Threaded an explicit `enableTun bool` through the whole config pipeline so the desired TUN state is never inferred twice; removed the now-unused `coreSetTunEnabled` helper; documented the narrower roles of `coreSetTunEnabledAt` and `coreReloadConfigFileAt`.
- `SetMode` (rule / global / direct) still uses `PATCH /configs mode=…` — the correct call for this endpoint, it mutates the dispatcher without touching TUN state.
- Aligned TUN defaults with Mihomo's reference defaults to fix 0–2% packet loss on UDP-heavy workloads (gaming / voice). The generated `tun:` block no longer force-switches Windows to `stack: system` and no longer prepends `tcp://any:53` to `dns-hijack`; the default is now `stack: gvisor`, `auto-route: true`, `auto-detect-interface: true`, `strict-route: false`, `dns-hijack: [any:53]` on every platform. `sniffer.enable` and `find-process-mode: strict` are no longer force-enabled either — Mihomo's own defaults (or whatever the subscription ships) stay intact.
- Added a new **Settings → TUN & traffic tuning** card that lets the user override individual fields on top of whatever the active subscription ships: `stack` (default / gvisor / system / mixed), `auto-route`, `auto-detect-interface`, `strict-route`, `dns-hijack` (comma-separated list), `mtu`, `device`, `sniffer`, `find-process-mode`. Each control has a "Default" option that restores inheritance from the subscription / core default. Preferences are persisted to `prefs.json` next to `profiles.json` and pushed to the running core via the existing `PUT /configs?force=true` path — no core restart, no wintun / utun re-creation.
- Rules editor now shows subscription / extended-config rules as a read-only `subscription.rules` list on the right pane. Each baseline rule has a delete / restore toggle that writes the exact rule string into `delete.rules` of the rules merge template, so a subscription rule can be suppressed without editing the subscription YAML and restored later. Previously the right pane only showed custom `prepend.rules` / `append.rules`.
- Bumped the default app window to 1200×820 (min 960×640) so the rules editor, proxy-groups editor and advanced YAML modals fit without cramping. Existing window state is not persisted, so the new defaults apply on next launch.
- Proxy-group normalization now preserves proxy / group / provider names verbatim, including trailing whitespace. Subscriptions whose `proxies:` entries contain trailing spaces (e.g. `"🇦🇪 Intermark.Global [vless - grpc] "`) no longer produce `proxy group[…]: '…' not found` when an extended config without rules is layered on top.
- Proxy Groups editor now mirrors the Rules editor UX: a read-only `subscription.proxy-groups` list shows every group that the subscription or extended config ships, and each baseline group has a delete / restore toggle that writes the group name into `delete.proxy-groups` of the proxy-groups template. Groups can be suppressed without editing the upstream YAML and restored later.
- Rules screen is now flat (no more card-inside-card), drops the technical lead text and the "Reachable: \\.\pipe\…" line, and only surfaces controller errors while Sloth is actually connected — the screen stays clean when the core is not running.
- Removed the "Direct" mode button from the Home mode selector. Routing on Home is now just Rule / Global (a 2-segment slider); the Proxies diagnostics screen keeps Direct for completeness. Onboarding tour copy was updated to match, and the Russian locale now uses "Подключиться" / "Отключиться" instead of the shorter imperative.
- Settings → Info card was tidied up. The "Developer: Nemu-x" line was removed (the GitHub icon in the top-right corner is the single attribution), the redundant "Stable channel" button was dropped, and the KPI grid + action buttons now use a vertical layout so "Check for updates" / "Download installer" / "Open release page" no longer overflow each other at narrow widths.
- Windows tray icon is now fully wired via `getlantern/systray` and the bundled `build/windows/icon.ico`. Show Window / Hide Window / Connect (+ live label Connect / Connecting… / Disconnect) / Quit menu entries are available; the existing Close-to-Tray, Start-Minimized and Launch-on-Startup toggles therefore start behaving the way the settings screen already advertises.
- Launch on Startup on Windows is registered against `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` with the `--minimized` flag, so the app silently starts into the tray at sign-in. Toggling the switch in Settings writes the key in-place; toggling it off deletes it. Start Minimized on the current launch is detected from the `--minimized` CLI flag and hides the window before the first paint.
- Windows tray: migrated from the unmaintained `getlantern/systray` to `fyne.io/systray` and added a native-hook double-click handler — **double-click on the tray icon now restores the main window**, **right-click opens the options menu**, and a single left-click is inert (standard tray UX used by Telegram, Discord and most Windows desktop clients). The double-click detector lives on the `SetOnTapped` / `WM_LBUTTONUP` hook with a 500 ms Windows-standard debounce.
- Settings → TUN & traffic tuning is now accessed via a **Configure…** button that opens a dedicated modal (`.tunSettingsModal`), replacing the tall inline card. The Settings column shows only a compact summary line (Stack / Auto-route / Sniffer), so the TUN controls no longer push the rest of the settings below the fold.
- Removed the automatic Rule-mode proxy-group picker entirely. Iterating on anchor / first-safe heuristics kept reintroducing "stickiness" on reconnect (UI momentarily picking GLOBAL / Auto / a stale group, which triggered a frontend refresh loop that ran 24× every 350 ms and manifested as multiple disconnect-reconnect cycles + UI lag). The Connect path now does exactly ONE thing automatically: if the active profile has a persisted `LastGoodGroup` (the user's last explicit `SelectProxyGroup` click for this profile, stored in `profiles.json`) and that group is still present in `/proxies`, it is copied back into `ActiveGroup` so the Proxies screen keeps highlighting the user's own choice across reconnects, app restarts, traffic-mode flips and mode changes. Otherwise `ActiveGroup` stays empty — the Proxies screen shows `—` on a first-ever connect, and the user clicks a group once to set it. That click persists onto the profile and this sticky-restore picks it up on every subsequent connect. Built-in policy tokens (GLOBAL / DIRECT / REJECT / REJECT-DROP / PASS) are filtered even if a stale sticky value somehow names one. Switching profiles re-hydrates `LastGoodGroup` from the newly activated profile, so profile A's MainGroup never leaks into profile B. The frontend warmup nudge now only polls while `/proxies` is returning an empty group list (real warmup), not while `activeGroup` is empty — empty `activeGroup` is now a valid steady state, so that branch no longer spins `refresh()`.
- Bare-subscription fallback now emits `MATCH,Manual` (a `select` group that lists `Auto` first plus every provider entry) instead of `MATCH,Auto`. Default routing still flows through `Auto` (Manual → Auto → url-test), but users can click an individual node in Manual without hitting Mihomo's 400 on url-test groups. `pruneFallbackAutoManualIfCustom` rewrites both MATCH,Auto and MATCH,Manual to a custom group when the subscription / merge template ships real groups, so existing merge templates keep working.
- Fixed a reconnect regression where a transient subscription HTTP failure (TUN up-race returning fake-ip timeouts, origin 5xx, captive portal, VPN flap) silently regressed a working full profile into Sloth's bare `sub1 + Manual` fallback on the very next Connect — users saw their real groups (e.g. `♻️ Automatic`, `Nemu-X-*` providers) disappear mid-session and be replaced by `Manual[COMPATIBLE]` routing. `tryWriteMergedFullProfile` now writes the last-known-good subscription body to `subscription.cache.yaml` in the runtime dataDir on every successful fetch and replays it when a later fetch fails, so reconnects keep using the real profile until a fresh full-profile response arrives. The bare fallback is now reserved strictly for first-ever connects where no subscription body has ever been cached.
- Flipped subscription body reads to cache-first on Connect. Previously every Connect did a blocking HTTP fetch of the top-level subscription YAML with up to 50 s origin timeout on the critical path — if the provider was slow / flaky, Connect hung for seconds even though Mihomo could have started immediately from the last-known-good body. `tryWriteMergedFullProfile` now reads `subscription.cache.yaml` first when it exists and schedules a background refresh (deduped per-dataDir via `inflightSubscriptionBGFetch`) to repopulate the cache for the next Connect. Explicit "Refresh subscription" (manual + scheduled auto-update) does a blocking fetch that updates the cache, so reconnects triggered by a refresh still see fresh bodies. Only the first-ever Connect for a profile (or one after Clear Cache) still blocks on the network. This restores the "instant reconnect" behaviour users had before the multi-tier auto-picker cycle and removes the "sometimes fast, sometimes slow" variance.
- Settings page layout tightened: the Info / updates card now sits inside the two-column `settingsGridCompact` next to Data & Diagnostics instead of spanning a full third row underneath it, so the panel fits without scrolling at 1200×820.
- Diagnostics tail reader now falls back to the newest rotated `service_*.log` when `service_latest.log` is missing (flexi_logger leaves only timestamped files if the core is killed mid-rotation), so Export Diagnostics Bundle stops returning "no runtime log file found" for sessions where rotation happened. The `ipc start finished` debug log entry also records the exact `logDir` the privileged service was told to write to — so the next "service logs missing" report is diagnosable from a single debug file.
- Added support for parsing `mieru://` and `mierus://` subscription URIs (protocol: https://github.com/enfein/mieru). The parser covers the full Mihomo `mieru` proxy field surface — `server`, `port` (+ `port-range`), `username`, `password`, `transport`, `udp`, `handshake-mode`, `multiplexing` — so pasting a `mieru` link into the Proxies import dialog produces a working proxy entry without manual YAML editing.
- macOS: native menu bar tray with embedded `trayicons/mono.png`, CGO defaults for Wails builds, Dock **Quit** parity when close-to-tray is enabled, richer tray menu (navigation + modes + traffic), and CI asserts `mono.png` before packaging. Windows release workflow asserts `build/windows/icon.ico` and synced `trayicons/sloth.png` after `desktop:resources`.

### Русский

- Жизненный цикл ядра переработан на модель долгоживущего core: Mihomo теперь работает как фоновой процесс, привязанный к активному профилю. Холодный старт платится только при первом Connect после запуска приложения; последующие Connect / Disconnect / смены traffic-режима / обновления подписки / сохранения темплейтов идут за миллисекунды и больше не дёргают wintun / utun адаптер.
- Убран прогрессивный цикл "подождать появления Meta TUN" с тремя перезапусками Mihomo на Windows — он конфликтовал с внутренними retry самого Mihomo и в 3–6 раз замедлял холодный старт. Теперь за bring-up TUN полностью отвечает Mihomo.
- Починен 8-секундный re-init wintun / reconnect на Windows. Runtime YAML теперь несёт реальное намерение по TUN (`tun.enable: true` при Connect в TUN, `false` в остальных случаях), а все runtime-изменения идут полным `PUT /configs?path=<abs>&force=true`, а не переключением TUN через `PATCH /configs`. Адаптер wintun / utun больше не пересоздаётся на каждом Connect, Disconnect, смене traffic-режима, обновлении подписки и сохранении темплейта — жизненным циклом адаптера полностью владеет внутренний retry Mihomo.
- Все runtime-обновления объединены в одной точке входа `applyRuntimeConfig(profile, traffic, enableTun)`. `Connect`, `Disconnect`, `SetTrafficMode`, сохранения YAML профиля, сохранения Extend Config / Rules / Proxy Groups, а также периодический subscription refresh идут через одинаковый путь "regenerate → PUT reload".
- Overlay DNS fake-ip (`dns.enable`, `dns.enhanced-mode=fake-ip`, `dns.fake-ip-range=198.18.0.1/16`, DNS hijack-правила) теперь добавляется только при `tun.enable: true`. В чистом proxy-режиме TUN-специфичный DNS больше не прокидывается.
- `PATCH /configs tun.enable=false` остался ровно для одного случая — pre-shutdown graceful teardown на macOS / Windows, прямо перед убийством Mihomo, чтобы utun / wintun корректно размотался (закрывает давнюю гонку, когда адаптер мог оставаться "включённым" после выхода из GUI).
- Параметр `enableTun bool` протянут сквозь весь config pipeline, чтобы желаемое состояние TUN нигде не выводилось дважды; удалён неиспользуемый хелпер `coreSetTunEnabled`; задокументированы более узкие роли `coreSetTunEnabledAt` и `coreReloadConfigFileAt`.
- `SetMode` (rule / global / direct) по-прежнему идёт через `PATCH /configs mode=…` — это корректный вызов для этого endpoint-а: он меняет диспетчер, не трогая состояние TUN.
- TUN-дефолты приведены к эталонным значениям Mihomo, чтобы убрать потери 0–2% на UDP-нагрузке (игры / голос). Генерируемый блок `tun:` больше не переключает Windows на `stack: system` принудительно и не добавляет `tcp://any:53` в `dns-hijack`; дефолт на всех платформах теперь `stack: gvisor`, `auto-route: true`, `auto-detect-interface: true`, `strict-route: false`, `dns-hijack: [any:53]`. `sniffer.enable` и `find-process-mode: strict` тоже больше не форсируются — значения по умолчанию из Mihomo (или то, что приходит в подписке) остаются нетронутыми.
- Добавлена новая карточка **Settings → TUN & traffic tuning**, которая позволяет пользователю переопределять отдельные поля поверх того, что приходит в подписке: `stack` (По умолчанию / gvisor / system / mixed), `auto-route`, `auto-detect-interface`, `strict-route`, `dns-hijack` (список через запятую), `mtu`, `device`, `sniffer`, `find-process-mode`. У каждого контрола есть вариант «По умолчанию», возвращающий наследование от подписки / дефолта ядра. Настройки сохраняются в `prefs.json` рядом с `profiles.json` и пушатся в запущенное ядро через существующий `PUT /configs?force=true` — без рестарта ядра и без пересоздания wintun / utun.
- Редактор правил теперь показывает правила из подписки / extended config отдельной read-only секцией `subscription.rules` в правой панели. У каждого baseline-правила есть переключатель удалить / вернуть, который записывает точную строку правила в `delete.rules` merge-темплейта rules, так что правило из подписки можно подавить без правки YAML самой подписки и потом восстановить. Раньше в правой панели были только пользовательские `prepend.rules` / `append.rules`.
- Увеличено дефолтное окно приложения до 1200×820 (минимум 960×640), чтобы редактор правил, редактор proxy-групп и advanced YAML-модалки помещались без сжатия. Сохранённый размер окна не переносится — новые дефолты применяются при следующем запуске.
- Нормализация proxy-групп теперь сохраняет имена proxy / group / provider посимвольно, включая пробелы на конце. Подписки, где у `proxies:` есть хвостовые пробелы (например, `"🇦🇪 Intermark.Global [vless - grpc] "`), больше не дают `proxy group[…]: '…' not found`, когда поверх накладывается extended config без секции rules.
- Редактор Proxy Groups теперь работает по аналогии с редактором правил: появился read-only список `subscription.proxy-groups` со всеми группами из подписки и extended config, и у каждой baseline-группы есть переключатель удалить / вернуть, который записывает имя группы в `delete.proxy-groups` шаблона proxy-групп. Группы можно подавить, не правя верхний YAML, и позже восстановить.
- Экран Rules стал плоским (без "экран в экране"), убраны технический лид-текст и строка "Reachable: \\.\pipe\…", а ошибки контроллера теперь показываются только когда Sloth действительно подключён — если ядро не запущено, экран остаётся чистым.
- На главном экране убрана кнопка режима "Direct". Переключатель на Home теперь только Rule / Global (двухсегментный), экран диагностики Proxies сохраняет Direct для полноты. Обновлены тексты онбординг-тура, а в русской локали «Connect» / «Disconnect» стали "Подключиться" / "Отключиться".
- Карточка Settings → Info приведена в порядок. Строка "Developer: Nemu-x" убрана (в правом верхнем углу и так есть GitHub-иконка), лишняя кнопка "Stable channel" удалена, а сетка KPI и ряд кнопок теперь раскладываются вертикально, так что "Check for updates" / "Download installer" / "Open release page" больше не наезжают друг на друга на узких окнах.
- Иконка трея на Windows теперь полностью работает через `getlantern/systray` и вшитый `build/windows/icon.ico`. В меню доступны Show Window / Hide Window / Connect (с живой меткой Connect / Connecting… / Disconnect) / Quit; существующие переключатели Close-to-Tray, Start Minimized и Launch on Startup начинают вести себя так, как и обещает экран настроек.
- Launch on Startup на Windows регистрируется в `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` с флагом `--minimized`, так что при входе в систему приложение тихо стартует в трее. Тумблер в Settings пишет ключ на месте; при выключении — удаляет. Start Minimized для текущего запуска определяется по CLI-флагу `--minimized` и скрывает окно до первого кадра.
- Трей Windows: мигрировали с заброшенного `getlantern/systray` на `fyne.io/systray` и добавили нативный хук на двойной клик — **двойной клик по иконке трея теперь восстанавливает главное окно**, **ПКМ открывает меню опций**, а одиночный ЛКМ не делает ничего (стандартное поведение десктопных трей-клиентов — Telegram, Discord и т.п.). Детектор двойного клика сидит на `SetOnTapped` / `WM_LBUTTONUP` с дебаунсом 500 мс (системный стандарт Windows).
- Settings → TUN & traffic tuning теперь открывается кнопкой **Настроить…** в отдельном модальном окне (`.tunSettingsModal`), взамен длинной встроенной карточки. В разделе Settings остаётся компактная строка-сводка (Stack / Auto-route / Sniffer), так что TUN-настройки больше не выталкивают остальные блоки за край экрана.
- Автоподбор прокси-группы в режиме Rule полностью удалён. Эвристики "якорь / первая безопасная" раз за разом приносили "залипания" при реконнекте (UI на миг уходил в GLOBAL / Auto / устаревшую группу, что запускало фронтовый refresh-цикл по 24 тика каждые 350 мс и выглядело как несколько disconnect-reconnect подряд с подлагиванием). Теперь на Connect автоматически делается ровно ОДНО: если у активного профиля есть сохранённый `LastGoodGroup` (последний ручной клик по `SelectProxyGroup` именно для этого профиля, в `profiles.json`) и такая группа есть в текущем `/proxies` — она копируется в `ActiveGroup`, чтобы экран Proxies продолжал подсвечивать выбор пользователя через реконнекты, перезапуски, смены traffic-режима и смены mode. Если sticky нет — `ActiveGroup` остаётся пустым: на первом в жизни Connect-е Proxies показывает `—`, пользователь один раз кликает группу, клик сохраняется на профиле, и дальше sticky-восстановление подтягивает его на каждом Connect-е. Встроенные токены (`GLOBAL` / `DIRECT` / `REJECT` / `REJECT-DROP` / `PASS`) отфильтрованы — даже если stale sticky указывает на один из них, восстановление не сработает. При переключении профиля `LastGoodGroup` подгружается из нового активного профиля, так что MainGroup из профиля А не протекает в профиль Б. Frontend warmup-nudge теперь пулит `refresh()` только пока `/proxies` реально пуст (настоящий warmup), а не пока `activeGroup` пуст — пустой `activeGroup` стал валидным устойчивым состоянием.
- Fallback для "голой" подписки теперь пишет `MATCH,Manual` (группа `select`, где первым пунктом идёт `Auto`, затем все записи провайдера) вместо `MATCH,Auto`. Дефолтная маршрутизация по-прежнему проходит через `Auto` (Manual → Auto → url-test), но пользователь может выбрать конкретный узел в Manual без 400-й ошибки Mihomo на url-test группах. `pruneFallbackAutoManualIfCustom` переписывает и MATCH,Auto, и MATCH,Manual на реальную группу, если подписка / merge template приносит свои группы — существующие merge templates продолжают работать.
- Починен регресс при переподключении, когда временный HTTP-сбой подписки (гонка с поднимающимся TUN и fake-ip таймауты, 5xx от сервера, captive portal, флап VPN) тихо роняла рабочий full profile в "голый" `sub1 + Manual` fallback на следующем же Connect — пользователь видел, как реальные группы (`♻️ Automatic`, провайдеры `Nemu-X-*`) посреди сессии исчезают и сменяются маршрутизацией `Manual[COMPATIBLE]`. `tryWriteMergedFullProfile` теперь на каждом успешном fetch-е кладёт сырое тело подписки в `subscription.cache.yaml` рядом с runtime-конфигом и при следующем падении сетевого запроса переигрывает его, так что переподключения продолжают работать на реальном профиле пока не придёт свежий full-profile. Bare fallback теперь включается строго на первом в жизни Connect-е, когда ни одного успешного ответа подписки ещё не было.
- Чтение тела подписки на Connect переведено на cache-first. Раньше каждый Connect делал блокирующий HTTP-запрос к верхнеуровневому YAML подписки с таймаутом до 50 с прямо на критическом пути — если провайдер был медленным/тупил, Connect висел секундами, хотя Mihomo мог бы стартовать мгновенно от последнего известного хорошего тела. `tryWriteMergedFullProfile` теперь сначала читает `subscription.cache.yaml`, если он есть, и запускает фоновое обновление (дедуп по dataDir через `inflightSubscriptionBGFetch`) чтобы перезаписать кэш для следующего Connect. "Refresh subscription" (ручной + плановый auto-update) делает блокирующий fetch с обновлением кэша, так что реконнект после refresh всё равно видит свежее тело. Только первый в жизни Connect для профиля (или после Clear Cache) всё ещё блокируется на сети. Это возвращает поведение "мгновенный реконнект", которое было до эксперимента с многоуровневым авто-пикером, и убирает разброс "то быстро, то медленно".
- Компоновка экрана Settings поджата: карточка Info / updates теперь встроена внутрь двухколоночного `settingsGridCompact` рядом с Data & Diagnostics, а не занимает целую отдельную третью строку под ним, — панель помещается без скролла на 1200×820.
- Чтение хвоста логов теперь откатывается к самому свежему ротированному `service_*.log` если `service_latest.log` отсутствует (flexi_logger оставляет только timestamped-файлы, если ядро убили посреди ротации), так что Export Diagnostics Bundle перестаёт возвращать "no runtime log file found" для сессий, в которых ротация произошла. В debug-лог на старте ядра теперь пишется точный `logDir`, переданный привилегированному сервису, — при очередной жалобе "сервисных логов нет" это видно в debug-файле.
- Добавлен парсинг ссылок `mieru://` и `mierus://` (протокол: https://github.com/enfein/mieru). Парсер покрывает весь набор полей `mieru`-прокси Mihomo — `server`, `port` (+ `port-range`), `username`, `password`, `transport`, `udp`, `handshake-mode`, `multiplexing`, — так что вставка `mieru`-ссылки в диалог импорта Proxies даёт рабочую запись прокси без ручной правки YAML.
- macOS: нативный трей в строке меню с вшитым `trayicons/mono.png`, дефолтный CGO для сборок Wails, корректный **Quit** из Dock при режиме «закрыть в трей», расширенное меню трея (навигация + режимы + трафик), в CI проверяется наличие `mono.png` перед упаковкой. В Windows workflow после `desktop:resources` проверяются `build/windows/icon.ico` и синхронизированный `trayicons/sloth.png`.

### 中文

- 核心生命周期重构为长驻核心模式：Mihomo 作为长驻进程与激活的配置绑定。启动后的首次 Connect 承担冷启动成本，之后的 Connect / Disconnect / traffic 模式切换 / 订阅刷新 / 模板保存均为毫秒级，不再反复折腾 wintun / utun 适配器。
- 移除了 Windows 上 "等待 Meta TUN 出现" 并最多重启 Mihomo 三次的渐进式重试循环 — 它与 Mihomo 自身的 wintun 重试互相冲突，使冷启动慢了 3–6 倍。现在 TUN 的拉起完全由 Mihomo 负责。
- 修复 Windows 上 8 秒 wintun 重初始化 / 重连回归。Runtime YAML 现在直接写入真实的 TUN 意图（TUN 模式 Connect 时为 `tun.enable: true`，其余情况为 `false`），所有运行时变更均通过 `PUT /configs?path=<abs>&force=true` 整体重载，而不再通过 `PATCH /configs` 切换 TUN。wintun / utun 适配器不再在每次 Connect、Disconnect、traffic 切换、订阅刷新、模板保存时被拆除，适配器生命周期完全由 Mihomo 自身的 retry 管理。
- 所有运行时更新统一到单一入口 `applyRuntimeConfig(profile, traffic, enableTun)`。`Connect`、`Disconnect`、`SetTrafficMode`、配置 YAML 保存、Extend Config / Rules / Proxy Groups 模板保存以及周期性订阅刷新全部走同一条 "regenerate → PUT reload" 路径。
- DNS fake-ip overlay（`dns.enable`、`dns.enhanced-mode=fake-ip`、`dns.fake-ip-range=198.18.0.1/16`、DNS hijack 规则）现在仅在 `tun.enable: true` 时注入。纯 proxy 模式不再携带 TUN 专属 DNS。
- `PATCH /configs tun.enable=false` 仅保留一个用途：macOS / Windows 关机前 graceful teardown，即将结束 Mihomo 进程时让 utun / wintun 优雅回收（修复 GUI 退出后适配器可能保持 "粘连打开" 的长期竞态）。
- 在整个配置管线中显式传递 `enableTun bool`，避免 TUN 目标状态在两处被分别推断；移除未使用的 `coreSetTunEnabled` 辅助函数；更新 `coreSetTunEnabledAt` 与 `coreReloadConfigFileAt` 的文档以反映其更窄的职责。
- `SetMode`（rule / global / direct）仍走 `PATCH /configs mode=…` — 这是该 endpoint 的正确调用：它改变调度器但不触碰 TUN 状态。
- TUN 默认值对齐 Mihomo 参考默认，修复 UDP 密集场景（游戏 / 语音）下 0–2% 的丢包。生成的 `tun:` 区块不再将 Windows 强制切换为 `stack: system`，也不再在 `dns-hijack` 前置 `tcp://any:53`；所有平台的默认值统一为 `stack: gvisor`、`auto-route: true`、`auto-detect-interface: true`、`strict-route: false`、`dns-hijack: [any:53]`。`sniffer.enable` 与 `find-process-mode: strict` 也不再强制开启，Mihomo 自身默认（或订阅自带）保持不变。
- 新增 **Settings → TUN & traffic tuning** 卡片，可在当前订阅的基础上逐项覆写：`stack`（默认 / gvisor / system / mixed）、`auto-route`、`auto-detect-interface`、`strict-route`、`dns-hijack`（逗号分隔）、`mtu`、`device`、`sniffer`、`find-process-mode`。每个控件都提供「默认」选项以恢复继承订阅 / 核心默认值。偏好会持久化到 `profiles.json` 旁边的 `prefs.json`，并通过现有的 `PUT /configs?force=true` 推送到运行中的核心，无需重启核心、无需重新创建 wintun / utun。
- 规则编辑器现在在右侧面板中以只读的 `subscription.rules` 区块展示订阅 / 扩展配置提供的规则。每条 baseline 规则都带有 "删除 / 恢复" 切换按钮，按下时会把该规则原字符串写入 rules merge 模板的 `delete.rules`，从而在不修改订阅 YAML 的前提下屏蔽订阅规则，并可随时恢复。之前右侧面板只显示自定义的 `prepend.rules` / `append.rules`。
- 应用默认窗口提升到 1200×820（最小 960×640），以便规则编辑器、代理分组编辑器以及 advanced YAML 弹窗都能舒适显示。先前保存的窗口尺寸不会迁移，新默认值将在下次启动时生效。
- 代理分组归一化现在原样保留 proxy / group / provider 名称，包含结尾空白。当订阅中某个 `proxies:` 名称带有尾随空格（例如 `"🇦🇪 Intermark.Global [vless - grpc] "`）时，在其上叠加不含 rules 的 extended config 不会再触发 `proxy group[…]: '…' not found`。
- 代理分组编辑器现在与规则编辑器保持一致：新增只读的 `subscription.proxy-groups` 区块展示订阅与扩展配置提供的全部分组，每一条都有删除 / 恢复切换按钮，按下时会把分组名写入代理分组模板的 `delete.proxy-groups`。可以在不修改上游 YAML 的情况下屏蔽分组，并可随时恢复。
- 规则屏幕重新设计为扁平布局（不再出现 "页中页"），移除技术前言与 "Reachable: \\.\pipe\…" 一行，只有在 Sloth 实际连接时才显示控制器错误 —— 核心未运行时页面保持整洁。
- 主页的 "Direct" 模式按钮已移除。主页的路由切换现在只有 Rule / Global（两段滑块），Proxies 诊断页仍保留 Direct 以完整展示。Onboarding 文案同步更新，俄文本地化将 "Connect" / "Disconnect" 改为 "Подключиться" / "Отключиться"。
- 设置 → 信息卡片整理完毕。删除 "Developer: Nemu-x"（右上角的 GitHub 图标即唯一署名），删除冗余的 "Stable channel" 按钮，KPI 网格与动作按钮改为纵向布局，这样 "Check for updates" / "Download installer" / "Open release page" 在窄窗口下不会再互相重叠。
- Windows 托盘图标现在通过 `getlantern/systray` 与打包的 `build/windows/icon.ico` 完整启用。菜单提供 Show Window / Hide Window / Connect（标题随状态切换为 Connect / Connecting… / Disconnect）/ Quit，对应设置中的 Close-to-Tray、Start Minimized、Launch on Startup 三项才真正与界面描述一致。
- Windows 的 Launch on Startup 会写入 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` 并附带 `--minimized` 参数，使应用在登录时静默启动到托盘。设置中的切换就地写入或删除该键。当前进程是否以 Start Minimized 启动，根据 `--minimized` CLI 参数判断，并在首次绘制前隐藏窗口。
- Windows 托盘：从停维护的 `getlantern/systray` 迁移到 `fyne.io/systray`，并新增原生双击钩子 —— **双击托盘图标恢复主窗口**，**右键打开选项菜单**，单次左键不做任何动作（与 Telegram、Discord 等桌面客户端一致的托盘 UX）。双击检测挂载在 `SetOnTapped` / `WM_LBUTTONUP` 上，使用 Windows 系统默认的 500 ms 去抖。
- Settings → TUN 与流量调优现在通过 **配置…** 按钮在独立模态窗口（`.tunSettingsModal`）中打开，替代原来的长表单卡片。设置列只保留简洁的摘要行（Stack / Auto-route / Sniffer），TUN 配置项不再把后续设置挤出屏幕。
- 完全移除 Rule 模式的自动选组。之前"锚点 / first-safe"启发式反复引入重连时的"粘连"（UI 瞬间落到 GLOBAL / Auto / 过期分组，触发前端 24 次 × 350 ms 的 refresh 循环，表现为连续多次断开—重连并伴随卡顿）。现在 Connect 只自动做一件事：如果当前配置有持久化的 `LastGoodGroup`（你对该配置最近一次 `SelectProxyGroup` 点击，保存在 `profiles.json` 中）并且该分组仍然出现在 `/proxies` 中，就把它复制回 `ActiveGroup`，让 Proxies 页面在重连、重启、traffic 模式切换、mode 切换时都继续高亮你自己的选择。若没有 sticky，则 `ActiveGroup` 保持为空 —— 首次 Connect 时 Proxies 页面显示 `—`，用户点一次分组即可；该点击会持久化到配置上，之后每次 Connect 由 sticky-restore 读回。内置 policy（`GLOBAL` / `DIRECT` / `REJECT` / `REJECT-DROP` / `PASS`）会被过滤，即使 sticky 意外指向它们也不会被恢复。切换配置会从新激活的配置重新水合 `LastGoodGroup`，配置 A 的 MainGroup 不会泄漏到配置 B。前端 warmup-nudge 现在只在 `/proxies` 返回空分组列表时轮询（真实的 warmup），而不再在 `activeGroup` 为空时轮询 —— 空 `activeGroup` 已经是合法的稳定状态。
- 裸订阅 fallback 现在写入 `MATCH,Manual`（`select` 分组，首项为 `Auto` 后接全部 provider 节点）而不是 `MATCH,Auto`。默认路由仍然经由 `Auto`（Manual → Auto → url-test），但用户可以在 Manual 中点选具体节点而不会触发 Mihomo 对 url-test 分组的 400。当订阅 / merge 模板提供真实分组时，`pruneFallbackAutoManualIfCustom` 会同时改写 MATCH,Auto 与 MATCH,Manual 指向自定义分组，旧的 merge 模板继续可用。
- 修复一个重连回归：订阅 HTTP 请求临时失败（TUN 拉起时 fake-ip 超时、源站 5xx、强制门户、VPN 抖动）会在下一次 Connect 把正常的 full profile 悄悄降级成 Sloth 的裸 `sub1 + Manual` fallback —— 用户看到自己的真实分组（`♻️ Automatic`、`Nemu-X-*` provider）在会话中途消失并被 `Manual[COMPATIBLE]` 路由取代。`tryWriteMergedFullProfile` 现在在每次成功拉取后把原始订阅体写入 runtime dataDir 的 `subscription.cache.yaml`，当后续请求失败时直接回放它，重连继续使用真实 profile 直到下一次 full-profile 成功。裸 fallback 现在严格保留给"从未成功拉过订阅"的首次 Connect。
- Connect 时的订阅体读取改为 cache-first。之前每次 Connect 都会在关键路径上以最长 50 s 超时阻塞抓取顶层订阅 YAML —— 如果上游慢 / 抖，Connect 就会挂住几秒，尽管 Mihomo 本可以立即用最近一次成功的 body 启动。`tryWriteMergedFullProfile` 现在优先读取 `subscription.cache.yaml`，并在后台调度一次刷新（按 dataDir 使用 `inflightSubscriptionBGFetch` 去重）以供下一次 Connect。"Refresh subscription"（手动 + 定时自动更新）仍会阻塞抓取并更新缓存，所以刷新触发的重连仍能拿到新 body。只有某个 profile 的首次 Connect（或 Clear Cache 之后）才继续在网络上阻塞。这恢复了多层自动选组实验之前的"瞬时重连"行为，也消除了"时快时慢"的抖动。
- Settings 页布局收紧：Info / 更新卡片现在嵌入到两列的 `settingsGridCompact` 中，与 Data & Diagnostics 并列，而不是在其下方独占整整第三行 —— 在 1200×820 下无需滚动即可完整显示。
- 日志尾部读取现在会在 `service_latest.log` 缺失时回退到最新的已轮转 `service_*.log`（如果核心在轮转中被杀，flexi_logger 只会留下时间戳文件），因此经历过轮转的会话不会再让 Export Diagnostics Bundle 只返回 "no runtime log file found"。核心启动时的 debug 日志现在也会记录传给特权服务的实际 `logDir` —— 下次再有"服务日志缺失"的反馈，从单个 debug 文件即可定位。
- 新增对 `mieru://` 与 `mierus://` 订阅 URI 的解析（协议：https://github.com/enfein/mieru）。解析器覆盖 Mihomo `mieru` 代理的完整字段面 —— `server`、`port`（含 `port-range`）、`username`、`password`、`transport`、`udp`、`handshake-mode`、`multiplexing`，因此把 `mieru` 链接粘贴到 Proxies 导入框就能直接生成可用的代理条目，无需手动改 YAML。
- macOS：原生菜单栏托盘，嵌入 `trayicons/mono.png`；Wails 构建默认启用 CGO；关闭到托盘时 Dock **退出**行为一致；托盘菜单扩展（导航 / 模式 / 流量）；CI 在打包前检查 `mono.png`。Windows 发布流程在 `desktop:resources` 后校验 `build/windows/icon.ico` 与同步的 `trayicons/sloth.png`。

---

## Sloth Clash desktop `0.2.1` — 2026-04-22

### English

- Fixed process-close handling in the Windows installer (target executable + neutral "not found" log wording).
- Added Monaco editor for advanced YAML editing (merge/config/rules/proxy groups), with improved clipboard/focus behavior.
- Improved subscription import/connect responsiveness by reducing blocking probe steps and avoiding extra warmup contention.
- Added stronger config pipeline validation and normalization (`rules -> policy` checks, escaped Unicode normalization for readable emojis).
- Persisted traffic mode (`proxy` / `tun`) across restarts.

### Русский

- Исправлена обработка закрытия процессов в Windows-инсталляторе (целевой exe + нейтральные сообщения "process not found").
- Добавлен Monaco для advanced YAML-редактирования (merge/config/rules/proxy groups), улучшено поведение буфера обмена и фокуса.
- Ускорены импорт подписки и первичное подключение за счет уменьшения блокирующих probe-шагов и лишних фоновых прогревов.
- Усилена валидация и нормализация config-pipeline (`rules -> policy`, нормализация escaped Unicode для читаемых emoji).
- Добавлено сохранение traffic mode (`proxy` / `tun`) между перезапусками.

### 中文

- 修复 Windows 安装器的进程关闭逻辑（目标可执行文件 + 中性 "未找到进程" 日志文案）。
- 为高级 YAML 编辑（merge/config/rules/proxy groups）接入 Monaco，并改进剪贴板与焦点行为。
- 通过减少阻塞式探测与不必要预热竞争，提升订阅导入与首次连接响应速度。
- 加强配置管线校验与规范化（`rules -> policy` 校验、escaped Unicode 规范化以显示可读 emoji）。
- 持久化 `traffic mode`（`proxy` / `tun`），重启后保持上次状态。

---

## Sloth Clash desktop `0.1.0` — 2026-04-19

### English

- First snapshot of the **Wails + Go + React** desktop app under `apps/sloth-clash-desktop`.
- **Prebuild** targets only the Wails tree (no `src-tauri`); service EXEs are pulled from [sloth-clash-service-ipc releases](https://github.com/Nemu-x/sloth-clash-service-ipc/releases).
- ESLint: separate profile for Vite config; relaxed `import-x` for `App.tsx` → `build/appicon.png`.
- First-run spotlight onboarding, GitHub release update checks (Windows in-place installer), optional NSIS desktop shortcut.

### Русский

- Первый снимок десктопа **Wails + Go + React** в `apps/sloth-clash-desktop`.
- **Prebuild** пишет только в дерево Wails (без `src-tauri`); сервисные `.exe` качаются с [релизов sloth-clash-service-ipc](https://github.com/Nemu-x/sloth-clash-service-ipc/releases).
- ESLint: отдельный профиль для `vite.config.ts`; ослаблен резолв импорта иконки в `App.tsx`.
- Онбординг (spotlight), проверка обновлений с GitHub, опциональный ярлык на рабочем столе в установщике.

### 中文

- 首个 **Wails + Go + React** 桌面应用快照（`apps/sloth-clash-desktop`）。
- **Prebuild** 仅面向 Wails 目录（无 `src-tauri`）；Windows 服务程序从 [sloth-clash-service-ipc 发行版](https://github.com/Nemu-x/sloth-clash-service-ipc/releases) 拉取。
- ESLint：为 Vite 配置单独规则；`App.tsx` 对 `build/appicon.png` 的导入不再被 `import-x` 拦截。
- 首次使用引导、GitHub 更新检测、安装程序可选桌面快捷方式。

