# ASUS FA608PM 黑苹果 EFI 与驱动修复

**[下载一键版 ZIP（Windows / macOS）](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/releases/download/efi-1.0.9-r2/FA608PM-OneClick.zip) · [双击说明和常见问题](EFI-Kit/OneClick/) · [硬件与系统要求](EFI-Kit/README.md) · [查看配置](EFI/OC/config.plist)**

### 第一次生成 EFI

1. 核对下方机型和系统版本，将 `FA608PM-OneClick.zip` 完整解压到本机独立的私人目录。**无需安装 Python**。已经使用 Apple 服务的机器请先看[旧身份迁移](EFI-Kit/OneClick/#已有自己的三码怎么办)。
2. Windows 双击 **`Windows-一键生成.cmd`**，macOS 双击 **`macOS-一键生成.command`**。首次联网补全组件，在本机生成三码和 ROM，分别校验两份配置。
3. 生成成功后，先将 **`FA608PM-USB/EFI`** 复制到备用 U 盘的 FAT32 引导分区根目录。接好外屏和 USB 鼠标，开机按 **Esc** 选 U 盘。OpenCore 1.0.9 DEBUG 保留 30 秒倒计时。

双屏版 `FA608PM-USB/Hybrid/EFI` 需要已安装的[配套显卡驱动](Display/)。脚本只在本地生成目录，不改内置引导。仓库 `EFI/` 是空白模板，**生成后的 EFI 含私人身份，请勿上传**。配置沿用原机放宽的系统保护设置，使用前先备份。

[一键版校验值与源码](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/releases/tag/efi-1.0.9-r2) · [手动版 ZIP](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/releases/download/efi-1.0.9-r1/FA608PM-EFI-1.0.9.zip)

## 实机环境

这份仓库记录华硕天选 6 Pro（FA608PM）上实际使用的两项修复，**RTL8852CE 无线联网**和 **RTX 5060 Laptop 搭配 Radeon 610M 的双屏镜像**。有线网卡单独打包。每个下载包都有文件清单、校验值和对应源码或补丁。

实机环境为 Ryzen 9 8940HX、macOS Tahoe 26.7.5（25G450）、Darwin `25.6.0` 和 OpenCore 1.0.9。其他系统构建、网卡子系统 ID 和面板布线需要另行验证。

仓库模板与 `EFI/OC/config.plist` 已于 **2026-12-31** 同步到本机当前在用的 EFI：22 个顶层 Kext、29 个启用条目、6 张 SSDT 和两条 ACPI 修正补丁、5 项 UEFI 驱动、USB 端口映射（`UTBMap.kext`）以及 CPU 名称参数 `revpatch=sbvmm,cpuname`。发布页的一键版 ZIP 仍是 `efi-1.0.9-r2` 构建；如需同步后的模板，请用仓库源码运行 `EFI-Kit/prepare.py`，或按[一键版说明](EFI-Kit/OneClick/README.md#校验范围与构建)重新打包。

## 下载

| 模块 | 适用范围与实测情况 | 文件 |
| --- | --- | --- |
| [RTL8852CE 无线](WiFi/) | TX6 0.8.5 S1，机主确认日常联网稳定。仅匹配 `10EC:C852 / 105B:E110 / Rev 01` | [无线驱动和完整源码](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/releases/download/v2026.12.30/FA608PM-RTL8852CE-S1.zip) |
| [混合显卡](Display/) | 外屏作主屏，1080p 60 Hz 硬件镜像。机主确认内屏流畅、双屏同步 | [四个配套驱动和补丁](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/releases/download/v2026.12.30/FA608PM-Hybrid-Display.zip) |
| [RTL8168 有线](Ethernet/) | RealtekRTL8111 2.4.2。EFI 已启用，与上游发布版一致，未做吞吐测试 | [有线驱动和源码](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/releases/download/v2026.12.30/FA608PM-RTL8111.zip) |

[完整发布页和 SHA-256](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/releases/tag/v2026.12.30) · [各包文件清单](manifest.json) · [校验下载文件](SHA256SUMS)

## 使用前先核对

1. 在 macOS 用 `uname -r` 核对内核版本。无线的前端、后端和旧版网络栈只为 `25.6.0` 配置。用其他内核时保留原有工作配置。
2. 保存可引导的 EFI 备份和独立恢复入口。无线与有线目录中的 `.plist` 都是合并参考，不能覆盖 `config.plist`。先在备用引导介质上验证，使用与当前 OpenCore 配套的 `ocvalidate` 检查合并结果。
3. 显示包来自 macOS 的 `/Library/Extensions`，需要匹配的完整驱动栈和辅助内核集合。请勿放入 `EFI/OC/Kexts`，也不要只换其中一个组件。
4. 两条 ACPI 补丁按当前固件表的签名、OEM Table ID、长度和目标字节精确匹配（`EXTGPP00` 的 `GPP0._PRW` 重命名、`Notebook` 的 `UAT2` 初始化）。固件更新后表结构可能改变，先复核匹配情况再套用。`UTBMap.kext` 对应本机三个 XHC 控制器和九个根端口，其他机型或接线不同的同型号机器不要直接套用。

在下载目录内用 `shasum -a 256 -c SHA256SUMS` 可一次核对三个包。只下载一个包时，可用 `shasum -a 256 文件名.zip` 对照相应行。解压后在包内运行 `shasum -a 256 -c SHA256SUMS.txt` 可逐文件复核。

## 哪些功能还未确认

- **蓝牙**（USB `0489:E122`）控制器已识别，采集时蓝牙处于关闭状态。配对、音频和长时间开启仍待确认。EFI 沿用本机蓝牙配置，未单独发布稳定版。
- **USB** 已确认三个控制器、九个根端口的映射及集线器拓扑；空闲接口仍需实物测试。
- **触控板**当前限制了 I²C 控制器匹配，内置触控板未接管。[隔离记录](Notes.md)解释了具体条件。请勿据此判断多点触控可用。
- **显示**在外屏 180 Hz 时曾出现内屏延迟。单内屏冷启动、热插拔、睡眠唤醒均未纳入这次可用范围。

公开模板不含本机身份、NVRAM 导出、无线网络信息、系统日志、Windows 引导或 Apple 系统驱动。各组件沿用各自上游许可。显卡部分及 EFI 所含的 1401 工具仅限非商业用途，详见 [Display/LICENSE](Display/LICENSE) 和 [EFI 来源](EFI-Kit/ORIGINS.md)。
