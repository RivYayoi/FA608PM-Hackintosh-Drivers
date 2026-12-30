# 仍待验证的项目

独立驱动发布包没有把蓝牙或触控板列为稳定功能。脱敏 EFI 保留本机在用的组合和匹配条件，方便复现。

## 蓝牙

Realtek 蓝牙控制器的 USB 型号为 `0489:E122`。实机配置依次启用 [RealtekBluetoothFirmware 1.0.3](https://github.com/Nguyen12345tt/RealtekBluetoothFirmware/releases/tag/1.0.3)、[BlueToolFixup 2.7.3](https://github.com/acidanthera/BrcmPatchRAM)、RealtekBTPatcher 1.0.3 和 [TX6BTCompat 1.0.0](https://github.com/SXM081115/TX6-RTL8852CE/tree/a741436a557e78bc6eb8b12de5e75191392194c3/Bluetooth)。其中第一项只改过外层目录名。曾观察到扫描启动，尚未确认稳定配对、音频和唤醒。单独的 S1 无线包不包含蓝牙组件。

## I²C 隔离

当前 [VoodooI2C 构建](https://github.com/dortania/build-repo/releases/tag/VoodooI2C-dc1d2df) 的两个匹配条件分别作用于控制器和 HID 设备。

| 匹配位置 | 本机条件 | 说明 |
| --- | --- | --- |
| VoodooI2C → VoodooI2CACPIAmdWtController | `IOPropertyMatch._UID` 为字符串 `"3"` | 只匹配本机 I2CD。内置触控板在另一条总线 |
| VoodooI2CHID → VoodooI2CHIDDevice | `compatible=PNP0C50`，`i2cAddress` 为整数 `21` | 限制 HID 设备匹配，排除本机的 ITE51368 |

即使设备地址符合，控制器未接管时，内置触控板仍无法使用。当前组合用于隔离问题，故只记录条件，不提供触控板安装包。
