# Realtek RTL8168 有线网卡

[下载有线驱动及源码](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/releases/download/v2026.12.30/FA608PM-RTL8111.zip) · [OpenCore 片段](OpenCore-Ethernet.plist)

本机 PCI 设备为 `10EC:8168`，匹配 RealtekRTL8111.kext 2.4.2 中的 `0x816810ec`。OpenCore 已启用这项扩展。包内三个文件与 [Mieze 发布的 2.4.2 Release](https://github.com/Mieze/RTL8111_driver_for_OS_X/releases/tag/2.4.2) 逐字节一致，未做本地代码修改。本次未测试网线连接、协商速率或吞吐量。

如需复用，将备份环境中的驱动目录与参考片段中的 `BundlePath` 对齐，避免重复添加。本机无线方案还涉及旧版网络栈，单独使用有线驱动时请勿套用无线的 Block 列表。

下载包内含[对应源码](https://github.com/Mieze/RTL8111_driver_for_OS_X/tree/8fd431a1b3bd4ade60e7f0263aae78436b3f7704)和 [GPL-2.0 文本](LICENSE)。原作者 Laura Müller，源码中的第三方声明保持原样。
