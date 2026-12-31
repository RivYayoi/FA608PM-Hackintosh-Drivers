# FA608PM 同机型使用说明

[下载一键版 ZIP](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/releases/download/efi-1.0.9-r2/FA608PM-OneClick.zip) · [一键版说明](OneClick/) · [发行页与校验文件](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/releases/tag/efi-1.0.9-r2) · [组件来源与许可](ORIGINS.md)

**适合已有 macOS 和可用回退入口、想用 U 盘测试这套配置的 FA608PM 用户。** 先接上外屏和 USB 鼠标，保留原机能启动的 EFI。仓库里的 `EFI` 还缺少本地补全的文件和四项机器身份。请先按下面的步骤生成私人副本。

## 1. 核对硬件和系统

| 项目 | 本机条件 | 不一致时 |
| --- | --- | --- |
| 主板与 CPU | 华硕天选 6 Pro FA608PM，Ryzen 9 8940HX，16 个物理核心 | AMD 内核补丁已按 16 核配置。同系列其他 CPU 不宜直接套用 |
| 显卡 | RTX 5060 Laptop GPU + Radeon 610M（AMD 164E），混合显示 | 内屏布线和独显直连模式可能不同。先确认外屏可用 |
| 系统 | macOS Tahoe 26.7.5（25G450），`uname -r` 为 `25.6.0` | 无线驱动和旧版网络栈锁定这一内核。不同版本先核对依赖 |
| 无线 | RTL8852CE，`10EC:C852`，子系统 `105B:E110`，Rev 01 | 仅芯片名相同仍可能无法匹配 |
| 有线与蓝牙 | RTL8168 `10EC:8168`，蓝牙 `0489:E122` | 有线已启用，蓝牙配对和音频尚未确认 |
| 输入设备 | 内置触控板处于 I²C 隔离状态 | 准备 USB 鼠标，建议同时备好外接键盘 |

这是从实机的 `EFI/OC` 整理出的 **OpenCore 1.0.9 DEBUG** 配置。安全相关设置也沿用了原机，包括 `SecureBootModel=Disabled`、`csr-active-config=430A0000` 和放宽 AMFI 检查的启动参数。这些设置会降低部分系统保护，使用前请评估风险。它们与电脑固件中的 Secure Boot 开关是不同设置。参见 [OpenCore 配置说明](https://github.com/acidanthera/OpenCorePkg/blob/6d8490d3236ad27d5b39063e0ebb55a79272d7a4/Docs/Configuration.tex)和 [Apple 对系统完整性保护的说明](https://support.apple.com/102149)。

模板已同步到 2026-12-31 实机在用的配置，另含本机维护加入的两条 ACPI 补丁（`EXTGPP00` 的 `GPP0._PRW` 重命名、`Notebook` 的 `UAT2` 初始化）、CPU 名称参数 `revpatch=sbvmm,cpuname` 和按本机端口整理的 `UTBMap.kext` USB 映射。两条补丁按当前固件表精确匹配，固件更新后需要重新核对；USB 映射对应本机三个控制器和九个根端口。详见[仍待验证的项目](../Notes.md)。

## 2. 生成副本

**新机器推荐双击生成。** 完整解压一键版到单独的私人目录。Windows 双击 `Windows-一键生成.cmd`，macOS 双击 `macOS-一键生成.command`。首次需要联网，程序会补全、生成三码和 ROM、回读文件，并自动运行两次 `ocvalidate`。这条路径无需安装 Python，完成后直接按[一键版说明](OneClick/)试启动。外屏和双屏配置都已生成，不必重复第 3、4 节的编辑和命令。

### 手动版与已有身份迁移

以下命令对应[手动版 ZIP](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/releases/download/efi-1.0.9-r1/FA608PM-EFI-1.0.9.zip)或[本版仓库源码](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/archive/refs/tags/efi-1.0.9-r2.zip)。本版源码含改进的下载重试、UUID 校验和隐私报错处理。

解压后进入能同时看到 `EFI` 和 `EFI-Kit` 的目录。使用 Python 3.9 或更高版本，无需安装第三方包、管理员权限或挂载系统分区。请在普通文件夹中运行。工具只生成一个新目录，不会写入现有 EFI、NVRAM、BCD 或启动顺序。

**首次尝试**建议先使用外屏。以下命令任选一条执行。生成目录在当前目录的上一级，已有同名目录时换个新名字。

Windows PowerShell

~~~powershell
py -3 .\EFI-Kit\prepare.py --mode external --out ..\FA608PM-USB
~~~

macOS 终端

~~~sh
python3 EFI-Kit/prepare.py --mode external --out ../FA608PM-USB
~~~

工具从 [sources.json](sources.json) 列出的固定上游补全 7 份归档中的指定文件，逐个核对 SHA-256。只向上游请求公开文件，不上传配置。完成时应显示 **158 files / 29 enabled kext entries**。显示 `NOT READY TO BOOT` 表示仍需填写身份。

**迁移已有同机型配置**可用 `--identity` 从自己的旧 `MacBookPro16,2` 配置中读取四项身份，跳过下一节的手工填写。下面是假设旧备份位于上一级目录的示例，请按实际路径调整。

~~~powershell
py -3 .\EFI-Kit\prepare.py --mode external --identity ..\MyBackup\EFI\OC\config.plist --out ..\FA608PM-USB
~~~

不联网时，可加 `--offline --donor ../MyBackup/EFI` 复用自己 EFI 中哈希完全一致的依赖，或使用 `--offline --cache ../Archives` 从本地归档补全。归档文件名以 `sources.json` 的 `name` 为准。`--donor` 只读取所需组件，不导入身份。离线缺文件或校验失败时会停止，不会产生半成品 EFI。

## 3. 手动版填写自己的三码和 ROM

只编辑**新生成的** `FA608PM-USB/EFI/OC/config.plist`。可使用 [ProperTree](https://github.com/corpnewt/ProperTree) 打开 `PlatformInfo → Generic`。保留 `SystemProductName = MacBookPro16,2`。已有可用配置时沿用这台机器原有的值。首次配置可用 [GenSMBIOS](https://github.com/corpnewt/GenSMBIOS) 按该机型生成，字段映射参见 [Dortania PlatformInfo](https://dortania.github.io/OpenCore-Install-Guide/AMD/zen.html#platforminfo)。

| 字段 | 类型 | 填写内容 |
| --- | --- | --- |
| `SystemSerialNumber` | String | Serial，12 位 |
| `MLB` | String | Board Serial，17 位 |
| `SystemUUID` | String | SmUUID，标准带连字符的 UUID |
| `ROM` | Data | 自己的 6 字节 Apple ROM。编辑器按十六进制显示时为 12 个字符，不能填成字符串 |

不要沿用空值、全零 ROM 或其他人的身份。不要把填好的目录、配置截图或启动日志公开上传。只改这四项即可，无需执行 OC Snapshot 或重新排序驱动。

## 4. 手动版校验和试启动

在第 2 步的工作目录运行校验。Windows 示例使用对应 [OpenCore 1.0.9 DEBUG 压缩包](https://github.com/dortania/build-repo/releases/download/OpenCorePkg-6d8490d/OpenCore-1.0.9-DEBUG.zip) 内的 `Utilities/ocvalidate/ocvalidate.exe`，假定已把该压缩包解压到上一级的 `OpenCore` 目录。

~~~powershell
py -3 .\EFI-Kit\prepare.py --check ..\FA608PM-USB
& ..\OpenCore\Utilities\ocvalidate\ocvalidate.exe ..\FA608PM-USB\EFI\OC\config.plist
~~~

~~~sh
python3 EFI-Kit/prepare.py --check ../FA608PM-USB
../OpenCore/Utilities/ocvalidate/ocvalidate ../FA608PM-USB/EFI/OC/config.plist
~~~

第一项检查文件内容、驱动路径、模式和身份格式，不检查序列号归属。第二项检查 OpenCore 配置结构，预期输出 `No issues found`。先通过这两项再测试。若自行调整了其他配置，严格的模板对比会报差异。

1. 使用空闲 U 盘上已有的 FAT32 EFI 分区，先确认目标盘。将**生成目录内的整个 `EFI` 文件夹**复制到分区根目录。根目录中应有 `EFI/BOOT/BOOTx64.efi` 和 `EFI/OC/config.plist`，避免多套一层 `EFI/EFI`。
2. 保持开盖和外屏连接。开机按 **Esc**，在华硕启动菜单选择 U 盘的 UEFI 项，进入 OpenCore 后选择自动找到的 macOS 系统卷。倒计时是 **30 秒**。按空格可以显示辅助项。无需更改 Windows 的默认启动顺序。
3. 先确认外屏、键鼠和网络可用。双屏依赖系统内已有的 [配套图形驱动](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/tree/main/Display) 和辅助内核集合。EFI 不能单独提供显卡加速，显卡包也不能放进 `EFI/OC/Kexts`。
4. 确认图形驱动已就绪后，重新执行第 2 步，改用 `--mode hybrid --out ../FA608PM-Hybrid`。补齐身份，再对这个新目录执行第 4 步的校验。先用外屏作为主屏，设置 1920 × 1080、60 Hz 硬件镜像。180 Hz 曾出现内屏延迟。

## 5. 模式和故障处理

原机三个自定义菜单项内含本机 NVMe 地址、GPT 分区 GUID 和 APFS 卷标识，已全部移除。工具改用 OpenCore 自动扫描，在生成时选择一套模式并写入该副本的全局 `boot-args`。模式对经此副本启动的 macOS 生效，不会自动在菜单中生成三个选项。

| `--mode` | 附加参数 | 适用场景 |
| --- | --- | --- |
| `auto`（默认） | 无 | 保留原机全局参数，自动发现系统卷 |
| `external` | `-nmgopfboff` | 跳过内屏复制，先测试外屏 |
| `hybrid` | `nmhybrid=1` | 已装好同版系统驱动，测试混合镜像 |
| `bt-recovery` | `-nmgopfboff -rtbtcompatoff` | 复现原机蓝牙排障入口的参数，未验证为通用恢复方案 |

- **看不到 U 盘时**，检查 FAT32 分区和 `EFI/BOOT/BOOTx64.efi` 路径，确认选择的是 UEFI 启动。实盘根目录的回退文件属于 Windows，公开套件改用与 OpenCore 主程序匹配的 x64 引导文件。
- **看不到 macOS 时**，确认复制的是工具生成的目录，核对 APFS 驱动是否完整。若已看到 macOS 卷但无法进入桌面，先退回原有可用引导。
- **无线未加载时**，在 macOS 核对 `uname -r` 和网卡子系统。见 [S1 匹配条件](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/tree/main/WiFi)。不要同时加载多套 RTW 驱动。
- **黑屏或卡住时**，关机后拔下测试 U 盘，用 Esc 选择原来的 Windows Boot Manager 或已知可用的 OpenCore。若更换过系统内显卡驱动，需使用对应的驱动和内核集合备份恢复，单纯拔掉 U 盘无法撤销系统改动。

本次验证了补全、身份格式检查、模式参数、文件比对和配置语法。未使用该脱敏副本在另一台机器上实机启动。请始终保留原有可用引导，勿整盘覆盖 EFI 分区。
