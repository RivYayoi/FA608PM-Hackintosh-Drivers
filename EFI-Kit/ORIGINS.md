# EFI 来源和脱敏范围

以此机型内置盘正在使用的 OpenCore 为基准，保留 6 张 SSDT、AMD 内核补丁、5 项 UEFI 驱动配置、22 个顶层 Kext、1 个工具和 30 秒菜单。29 个启用的 Kext 条目中有 7 个内嵌插件。保留两个原本就禁用的内嵌插件条目，避免重复启用 VoodooInput 或误启用 AirPortBrcmNIC。

## 与原机的差异

- 串号、主板编号和系统 UUID 为空，ROM 为全零。去掉三个自定义入口的磁盘路径，交由 OpenCore 自动扫描。保留平台型号和 PCI、USB 型号标识，这些是驱动匹配条件。
- 不收录 Microsoft、OCPANEL、旧配置、日志、NVRAM 转储、备用或未启用的整包 Kext。菜单资源、文件系统驱动和部分扩展由工具在本地补全。
- `EFI/BOOT` 使用上游 OpenCore X64 同版本可移动介质入口。补全后 `EFI/OC` 下除配置以外的 **154 个文件**与本机选择的文件逐项相同。`EFI/BOOT` 下另有 3 个上游文件。
- `sources.json` 中的配置摘要对应空白模板。核对过所有启用项、ACPI 长度与校验和、内嵌插件路径及发行包内容。二进制中可能包含原项目的公共构建环境路径，均来自对应上游发行文件。

## 对应源码及许可

[下载本版配套源码](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/releases/download/efi-1.0.9-r1/FA608PM-EFI-Sources.zip) · [补全来源及逐文件 SHA-256](sources.json)

| 内容 | 对应上游及说明 |
| --- | --- |
| OpenCore 1.0.9 DEBUG | [源码 6d8490d](https://github.com/acidanthera/OpenCorePkg/tree/6d8490d3236ad27d5b39063e0ebb55a79272d7a4) · [构建包](https://github.com/dortania/build-repo/releases/tag/OpenCorePkg-6d8490d) · [许可](Licenses/OpenCorePkg-LICENSE.txt) |
| 配置、ACPI 和引导工具 | 基于 [1401 v3.4.2](https://github.com/nullmoth/1401/tree/0c2838255fa64b056dcd91d89ad35924d080a3de)、OpCore Simplify 与 [AMD Vanilla](https://github.com/AMD-OSX/AMD_Vanilla) 等项目。保留 [OpCore Simplify 许可](Licenses/OpCore-Simplify-LICENSE.txt)、[1401 许可](Licenses/1401-LICENSE.txt)与[声明](Licenses/1401-NOTICE.md)。NullMothSafe 由 1401 提供，本套件限非商业用途 |
| RTL8852CE S1 | [无线补丁和说明](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/tree/main/WiFi)。`Wireless` 目录包含 TX6、S1 修改后的源码和原版 Realtek 固件。各自许可与署名随附 |
| RTL8168 | [Mieze RealtekRTL8111 2.4.2](https://github.com/Mieze/RTL8111_driver_for_OS_X/releases/tag/2.4.2)，源码见 `Ethernet`，保留 [GPL-2.0](Licenses/RealtekRTL8111-GPL-2.0.txt) |
| 蓝牙 | [RealtekBluetoothFirmware 与 RealtekBTPatcher 1.0.3](https://github.com/Nguyen12345tt/RealtekBluetoothFirmware/tree/1.0.3)、[TX6BTCompat 1.0.0](https://github.com/SXM081115/TX6-RTL8852CE/tree/a741436a557e78bc6eb8b12de5e75191392194c3/Bluetooth)。源码及固件声明在 `Bluetooth`，BlueToolFixup 见 `Common` |
| VoodooI2C 和 PS2 | [VoodooI2C dc1d2df](https://github.com/dortania/build-repo/releases/tag/VoodooI2C-dc1d2df)、[VoodooPS2 7eab4a3](https://github.com/dortania/build-repo/releases/tag/VoodooPS2-7eab4a3)。本机改动为 [UID](Input/VoodooI2C.patch)和 [HID 地址](Input/VoodooI2CHID.patch)两处筛选。`Input` 与 `Common` 附源码及原始许可。内置 VoodooInput 与独立 1.1.7 构建并非逐字节相同 |
| 其他通用扩展 | `Common/README.md` 与 `Common/origins.json` 记录 Lilu、VirtualSMC 及插件、BrightnessKeys、RestrictEvents、NVMeFix 等具体构建与来源 |

本地补全从 [OcBinaryData](https://github.com/acidanthera/OcBinaryData/tree/c97da35bc2e0f3905c70a99c9e0ff22435cbf0a7)、[OpenCore Legacy Patcher](https://github.com/dortania/OpenCore-Legacy-Patcher/tree/feef30bf3738f018cdb28cd1cb1188e6ea9910a4/payloads/Kexts)、[AppleMCEReporterDisabler](https://github.com/acidanthera/bugtracker/files/3703498/AppleMCEReporterDisabler.kext.zip)、[USBToolBox](https://github.com/USBToolBox/kext/releases/tag/1.2.0) 和 VoodooI2C 的指定发布包读取白名单文件。仅在你有权使用相应组件的环境下运行。工具不执行下载内容。各组件仍受原有许可约束。

Required Notice: Copyright (c) 2026 NullMoth Systems (https://nullmothsystems.com)
