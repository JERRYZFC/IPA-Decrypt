# iAppVM 兼容性适配

状态：重点兼容目标，正在验证替代运行时。尚未宣称 App Store 全流程兼容。

## 当前证据

当前 iAppVM 运行组合返回 `login/unicorn-executable-memory phase=5 errno=13 page=16384`：首次写入后切为 RX 成功，切回 RW 并再次写入后，第二次 RX 被拒绝。原生 Unicorn 也需要重复切换，移除预检不能解决该路径。

iAppVM 基于 LiveContainer。应用加载成功与运行中反复生成代码是不同能力。适配优先在 IPA Decrypt 内验证 WebKit / WebAssembly 加密后端，不依赖用户为 Guest 更改签名权限或调试状态。

## 独立兼容性探针

`IPA Compatibility Probe` 使用独立 Bundle ID 和临时随机测试身份，不接受 Apple ID 或密码。测试会连接 Apple 公共验证服务，并签名固定测试文本；不会修改 JIT 或签名配置。只分享固定阶段、结果、系统版本和耗时，临时身份及状态在结束后删除。

准备好 [构建文档](BUILDING.md) 所述运行资源后：

```sh
python3 scripts/build-compatibility-probe.py
python3 scripts/build-compatibility-probe.py --platform simulator
```

设备包位于 `dist/compatibility-probe/IPA-Compatibility-Probe-0.1.0-unsigned.ipa`，附 SHA256SUMS。将包导入当前 iAppVM，按已有签名流程启动，点击“开始检查”，然后分享结果文本，并注明 iAppVM、设备与系统版本。无需覆盖 IPA Decrypt 或修改账户数据。

检查顺序：

1. `web-runtime`：本地资源服务器与 WKWebView 初始化。
2. `amd-headers`：WebAssembly 设备证明上下文；空状态允许返回需要注册的状态。
3. `sap-sign-legacy`：与 App Store 相应的 legacy SAP 建立及固定文本签名。

模拟器基线：iOS 26.3.1，连续两次 `result=passed`，约 3 秒和 2 秒。设备 arm64 包构建与运行资源校验通过。iAppVM 上的探针结果待补充；不以模拟器结果代替容器真机验收。

## 后续接入条件

探针通过不等同于 App Store 已适配。完整兼容后端仍需覆盖 AMD 注册与持久化、SAP 签名、kbSync、账户身份隔离，以及登录、验证码、授权、历史版本、下载和解密。现有 App Store 流程仍使用原生引擎及预检；TestFlight 的默认签名操作保持原有行为。

能力选择应依据实际运行结果，不通过 App 名称或容器名称猜测。兼容路径失败时保留具体诊断，不静默反复登录、不混用 App Store / TestFlight 状态。

参考：[iAppVM 项目](https://github.com/Re13orn/iAppVM) · [设备签名说明](https://github.com/Re13orn/iAppVM/blob/main/docs/DEVICE-SIGNING.md)
