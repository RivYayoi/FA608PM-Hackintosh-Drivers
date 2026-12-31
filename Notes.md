# 仍待验证的项目

独立驱动发布包没有把蓝牙或触控板列为稳定功能。脱敏 EFI 保留本机在用的组合和匹配条件，方便复现。

## 蓝牙

Realtek 蓝牙控制器的 USB 型号为 `0489:E122`。实机配置依次启用 [RealtekBluetoothFirmware 1.0.3](https://github.com/Nguyen12345tt/RealtekBluetoothFirmware/releases/tag/1.0.3)、[BlueToolFixup 2.7.3](https://github.com/acidanthera/BrcmPatchRAM)、RealtekBTPatcher 1.0.3 和 [TX6BTCompat 1.0.0](https://github.com/SXM081115/TX6-RTL8852CE/tree/a741436a557e78bc6eb8b12de5e75191392194c3/Bluetooth)。其中第一项只改过外层目录名。2026-12-31 复核时控制器已识别，蓝牙处于关闭状态；稳定配对、音频和唤醒尚未确认。单独的 S1 无线包不包含蓝牙组件。

## USB 映射

`UTBMap.kext` 覆盖 XHC0（`1022:15B6`）、XHC1（`1022:15B7`）、XHC2（`1022:15B8`）三个控制器的九个根端口，由 USBToolBox 1.2.0 加载。2026-12-31 重启后已确认运行映射与集线器拓扑：XHC0 的四个 Type-C 端口（类型 9）、XHC1 的直连 Type-A（类型 3）与集线器上行（类型 255）、XHC2 的摄像头端口（类型 255）。集线器下游由系统驱动管理，蓝牙挂在 XHC1 集线器下游 3。空闲接口未做实物测试。

## ACPI 修正

模板主配置末尾的两条补丁只在匹配当前固件表时各应用一次：`EXTGPP00`（长度 1754）把重复的静态 `GPP0._PRW` 包改名为 `XPRW`，保留主表动态方法；`Notebook`（长度 62126）为旧版解释器初始化 `UAT2` 的固定包和缓冲区长度。2026-12-31 重启后两条补丁均已生效，校验和正确。没有替换 DSDT、丢弃 SSDT，也没有改动 CPU、电池、风扇参数或温控策略。

## I²C 隔离

当前 [VoodooI2C 构建](https://github.com/dortania/build-repo/releases/tag/VoodooI2C-dc1d2df) 的两个匹配条件分别作用于控制器和 HID 设备。

| 匹配位置 | 本机条件 | 说明 |
| --- | --- | --- |
| VoodooI2C → VoodooI2CACPIAmdWtController | `IOPropertyMatch._UID` 为字符串 `"3"` | 只匹配本机 I2CD。内置触控板在另一条总线 |
| VoodooI2CHID → VoodooI2CHIDDevice | `compatible=PNP0C50`，`i2cAddress` 为整数 `21` | 限制 HID 设备匹配，排除本机的 ITE51368 |

即使设备地址符合，控制器未接管时，内置触控板仍无法使用。当前组合用于隔离问题，故只记录条件，不提供触控板安装包。
