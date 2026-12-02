# IPA Decrypt · macOS 1.2.2 / iOS 1.1.1

## macOS 1.2.2 (build 14)

- Fix App Store SMS verification. The previous path requested an SMS challenge through a separate GrandSlam session, then submitted that code to a different pending Store login.
- Add an App Store SMS option before sign-in. It completes the SMS challenge on a persistent AppleAuth device, establishes the PET-backed Mac Store session on the same device context, and imports that session into the existing download, version-history and licensing engine.
- Keep trusted-device sign-in unchanged.
- Redesign Mac account management. Account rows and the sign-in form are separate steps, verification methods use an explicit segmented control, and errors, diagnostics and session settings have dedicated sections.

## macOS 1.2.1 (build 13)

- Fix valid IPAs whose empty ZIP directory entries carry compressed metadata. The previous helper stopped with `zip: write to directory` after the FairPlay model had already matched and page decryption was ready.
- Rewrite metadata-only directory entries while preserving the existing handling for regular files and empty directory markers.
- Verified against matching local and TestFlight IMBX packages and an Xfinity package: all completed with `complete=true` and `plaintext_verified=true`.
- Full Go tests, vet, race tests, the offline source suite, packaged-app signature checks and launch smoke tests pass.

## iOS 1.1.1 (build 11)

- Use the TCI interpreter for the native App Store engine, removing its need for dynamic executable memory and addressing the known permission-switch crash path in #3 and startup failure in #4.
- Bundle and verify seven pinned native resources; first sign-in no longer extracts them from an Apple restore image on the device.
- Distinguish missing, corrupt or unreadable resources and individual SAP setup/signing failures.

The maintainer confirmed successful sign-in in iAppVM. Cold-start resource loading, no-account provisioning, SAP signing, executable-memory denial regression and package checks passed. The original LCSign / TrollStore device configurations, downloads and decryption still require separate acceptance.

## 中文

iOS 登录引擎改用无需动态可执行内存的 TCI 解释器，并随包提供、校验原生登录资源。改进首次登录兼容性及资源／SAP 错误诊断。维护者已确认 iAppVM 可以登录；原 issue 中的 LCSign／TrollStore 真机组合及完整下载、解密仍待回测。

## Downloads / 下载

- `IPA-Decrypt-iOS-1.1.1-unsigned.ipa` — iOS 16+; install using a signing or installation method supported by your device.
- `IPA-Decrypt-macOS-1.2.2-arm64.dmg` — Apple Silicon, macOS 15+. Ad-hoc signed, not notarized.
- `IPA-Decrypt-source.zip` and `SHA256SUMS` included. Generated runtime resources must be prepared when building from source; see the build guide.

The iOS asset is byte-for-byte identical to the build 11 compatibility package tested by the maintainer. The Mac package contains the ZIP-directory decryption fix validated against the maintainer's local data.
