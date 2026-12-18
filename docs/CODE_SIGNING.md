# Code signing policy

Free code signing provided by [SignPath.io](https://about.signpath.io), certificate by [SignPath Foundation](https://signpath.org).

## What is signed

The Windows installers (`SlothClash-windows-amd64-installer.exe` and `SlothClash-windows-arm64-installer.exe`) of releases **after v0.12.0**. Version 0.12.0 and earlier are not signed.

The signature covers the installer file. The programs it installs, including the app, the mihomo core and the helper service, are not signed individually. macOS and Linux packages are not covered.

Release files are built from this repository by [GitHub Actions](https://github.com/Nemu-x/SlothClash/actions/workflows/desktop-artifacts.yml). Each signing request is approved by hand.

## Check a signature

In File Explorer, open the installer's **Properties → Digital Signatures**. The signer is **SignPath Foundation**. Or in PowerShell:

```powershell
Get-AuthenticodeSignature .\SlothClash-windows-amd64-installer.exe | Format-List Status, SignerCertificate
```

All release files are also listed in `SHA256SUMS`, which is signed separately. See [UPDATES.md](./UPDATES.md).

## Team roles

- Committers and reviewers: [Nemu-x](https://github.com/Nemu-x)
- Approvers: [Nemu-x](https://github.com/Nemu-x)

Contributions from anyone else are reviewed by a committer before they are merged.

## Privacy

See the [privacy policy](./PRIVACY.md) for every network request the app makes and how to turn it off where that is possible.

## Changes to your system

The installer adds the app, a Start menu shortcut, an uninstaller and the `slothclash://` link handler. If you install the helper service from the app, it runs with system privileges to manage the core and the TUN adapter. Proxy mode changes the Windows proxy settings while connected. The uninstaller removes the app and the helper service.

## Report a problem

If you believe a signed file is malicious or was not built from this repository, report it as described in [SECURITY.md](../SECURITY.md).
