# IPA 解密：iOS 1.0.5

修复 iOS 文件导入问题（[#2](https://github.com/Re13orn/IPA-Decrypt/issues/2)）。

- IPA 与 credential.bin 导入改用 UIKit 文档选择器。
- 修正选择器关闭与文件回调的交接，确保选中文件后进入导入流程。
- 补齐系统文件访问声明，保留 IPA 内容及凭据格式校验。

**下载**：`IPA-Decrypt-iOS-1.0.5-unsigned.ipa`，要求 iOS 16+，安装前需有效签名。附件另含源码与 SHA256SUMS。

Mac 沿用 [1.1.0 安装包](https://github.com/Re13orn/IPA-Decrypt/releases/download/v1.1.0/IPA-Decrypt-macOS-1.1.0-arm64.dmg)，本次未修改。

已通过真机 Release 构建、安装资源检查，以及 iOS 26.3 模拟器上的 IPA/凭据实际导入、取消重开和错误文件拒绝测试。反馈中的 iPhone 16 Pro Max / iOS 27.0.1 尚待用户确认；此版本未覆盖该真机环境。
