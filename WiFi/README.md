# RTL8852CE · TX6 0.8.5 S1

[下载无线驱动和源码](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/releases/download/v2026.12.30/FA608PM-RTL8852CE-S1.zip) · [OpenCore 片段](OpenCore-WiFi.plist) · [合并补丁](S1-on-RTW89-0.8.5.patch)

这套驱动用于 ASUS FA608PM 上的 Foxconn RTL8852CE。机主确认重启后日常联网稳定。没有可比较的同条件延迟数据，因此不承诺具体的降延迟幅度、吞吐量、隔空投送或休眠表现。

## 匹配和改动

| 检查项 | 本机构建 |
| --- | --- |
| PCI 设备、子系统、修订 | `10EC:C852`、`105B:E110`、`01`。两个 Info.plist 都要求 PCI 类别及修订值 `0x02800001` |
| 内核 | x86_64，Darwin `25.6.0`。相应条目的 MinKernel 与 MaxKernel 相同 |
| 主驱动 | `AirPort_RTW89-TX6-085-S1.kext`，`com.rtw89.driver`，0.8.5 |
| 内嵌前端 | `Contents/PlugIns/AirPortRTW89Front.kext`，`com.rtw89.front`，0.8.5 |
| 区分同名构建 | 后端 SHA-256 为 `9f49dbab73d792ebe674b62affd6c28e0d474687b4a78f21b57b482af1e78a65` |

TX6 适配核对了 PCI 卡型、供电状态和唤醒流程。S1 改的是连接后的普通后台扫描。正常信道每批最多两个，慢信道和跨频段切换单独处理。在系统发来扫描请求时，空闲、每秒至少 8 帧、每秒至少 50 帧对应的最短间隔分别为 30、90、300 秒。该策略可能让新热点出现在列表中的时间变晚。定向请求和断开连接后的扫描另行处理。固件未改动。

## 参考现有 OpenCore 配置

`OpenCore-WiFi.plist` 只保留实机 `Kernel → Add` 中的六项和 `Kernel → Block` 中的三项。先核对机器和内核，再以本机原有配置为基础合并，避免覆盖已有条目。

- 驱动包内 `Kexts/` 只包含 S1 主驱动，前端已嵌在其中。保留外层目录名，先载入主驱动再载入前端。不要并行启用 AirportRTW 2.3.3、其他 AirPort_RTW89 版本或额外的桥接驱动。
- 本机先加载 [Lilu](https://github.com/acidanthera/Lilu) 1.7.3、IOSkywalkFamily 1.0、IO80211FamilyLegacy 1200.12.2b1 和 AMFIPass 1.4.1，再加载 S1。四项依赖均未附带，旧版网络栈须由使用者自行准备。缺少配套依赖时，请保留原配置，尤其不要单独启用三项 Block。
- 同一内核上，实机对 IOSkywalkFamily、AppleSkywalkAVB 和 AppleEthernetRL 采用 `Exclude`。片段只记录这台机器的组合，未更改其内核范围。未导出整串全局启动参数。实机仍保留旧配置中的 `-nohe`，尚无证据表明它是 S1 的必需项。
- 使用已备份的备用引导环境测试。启动后可用 `kmutil showloaded | grep -E 'com\.rtw89\.(driver|front)'` 核对加载情况。两个版本号均为 0.8.5，仍须核对磁盘上的后端文件摘要。逐项复查联网、断线重连和手动选网。异常时一并恢复原来的 Kexts、Add 和 Block。

## 核对源码

下载包内 `Source/RTW89-TX6-S1.tar.gz` 包含应用补丁后的源码及校验过的原版固件。全部 1,725 个项目文件和 8 个固件与本机 S1 构建目录逐字节一致。主驱动和内嵌前端共 13 个文件，与内置 EFI 中启用的副本相同。

如需从上游开始，请使用 [FranciumOS-org/AirPort_RTW89 的 4e0b292](https://github.com/FranciumOS-org/AirPort_RTW89/tree/4e0b29276df9304ff9298647aeef5eb1e8b0518e)。适配参考 [SXM081115/TX6-RTL8852CE 的 a741436](https://github.com/SXM081115/TX6-RTL8852CE/tree/a741436a557e78bc6eb8b12de5e75191392194c3/WiFi)。两条路径已对比，结果一致，任选其一。

1. 直接应用 `S1-on-RTW89-0.8.5.patch`。
2. 先应用 `TX6-v0.8.5.patch`，再应用 `S1-on-TX6-0.8.5.patch`。

从下载包的根目录进入已打好补丁的源码，可在 macOS 运行以下检查。实验脚本仅生成本地构建产物。

~~~sh
tar -xzf Source/RTW89-TX6-S1.tar.gz
cd RTW89-TX6-S1
(cd firmware && shasum -a 256 -c SHA256SUMS)
mkdir -p build
c++ -std=c++17 tests/BoardTest.cpp -o build/board && build/board
c++ -std=c++17 -Isrc/kext -Isrc/compat_rtw89 ../ScanPolicyTest.cpp -o build/scan && build/scan
~~~

扫描测试覆盖 30,401 组时间和流量组合，以及重复请求、定向扫描和信道分批。构建驱动还需要 macOS、Xcode 命令行工具和配套 IO80211FamilyLegacy 可执行文件。设置 `FAMILY_BIN` 为该文件的绝对路径后，在源码目录运行以下命令。

~~~sh
test -f "$FAMILY_BIN" && make HOST_CPUS=6 SOURCE_COMMIT=4e0b292 FAMILY_BIN="$FAMILY_BIN" kext front
~~~

构建输出位于 `build/out`。原包的前端嵌在主驱动内，打包时先签前端再签主驱动。本次在 Windows 上复验源码、补丁和离线测试，未用 Xcode 重新生成发布二进制。

## 许可

保留上游 [GPL 文本](LICENSE)、[项目致谢](CREDITS.md)、[RTLAirLink 致谢](CREDITS-RTLAirLink.md)、[修改记录](MODIFICATIONS-RTLAirLink.md)及[原版 Realtek 固件许可](LICENCE.rtlwifi_firmware.txt)。本机 TX6 和 S1 修改记录见 [TX6.txt](TX6.txt)。第三方源文件沿用各自许可。
