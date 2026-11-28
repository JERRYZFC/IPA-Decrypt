# IPA 解密：iOS 1.0.6

针对 [#3](https://github.com/Re13orn/IPA-Decrypt/issues/3) 报告的登录崩溃，增强设备证明引擎的运行环境预检。

- 在实际写入内存后检查执行权限，并验证重复写入与权限切换，补全原先仅检查空白内存的预检。
- App Store 登录、下载、获取授权及历史版本操作在启动引擎前统一检查；不支持时停止操作并显示诊断。
- 重建双平台 iOS 原生组件，新增权限拒绝与资源清理测试。

**范围说明**：本次针对系统拒绝执行内存时的已知闪退路径进行提前拦截，不授予 JIT 权限，也不保证受限环境能完成 App Store 登录。本地 IPA 和凭据处理仍可用。反馈中的 iPhone 16 Pro Max / iOS 27.0.1 真机尚待回测。

**下载**：`IPA-Decrypt-iOS-1.0.6-unsigned.ipa`，iOS 16+，安装前需有效签名。附件含源码与 SHA256SUMS。

Mac 沿用 [1.1.0 安装包](https://github.com/Re13orn/IPA-Decrypt/releases/download/v1.1.0/IPA-Decrypt-macOS-1.1.0-arm64.dmg)。

已通过原生组件重建、真机 Release 构建、安装资源与离线回归检查；实际 ARM64 引擎自检在 iOS 26.3 模拟器上通过，未使用真实账户或网络请求。
