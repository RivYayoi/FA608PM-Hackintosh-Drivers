# FA608PM 双屏镜像修复

[下载配套文件](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/releases/download/v2026.12.30/FA608PM-Hybrid-Display.zip) · [相对上游的完整补丁](FA608PM-Hybrid-v3.4.1.patch)

## 实机验证范围

对应 RTX 5060 Laptop 与 Radeon 610M（AMD `164E`）内屏的混合显示组合，macOS 26.7.5（25G450）。开盖并连接外屏，从带 `nmhybrid=1` 的混合显示入口启动。外屏作主屏，1920 × 1080、60 Hz，硬件镜像。机主确认调整回 60 Hz 后内屏流畅、双屏同步。复测记录中有 11 次成功映射，没有映射拒绝。

外屏切到 180 Hz 时出现过内屏延迟。尚未验证仅用内屏冷启动、外屏热插拔、独立扩展桌面或睡眠唤醒。请勿据此推断 AMD 核显获得原生加速。

## 四个文件为什么要配套

原先内屏能被识别，但提交画面时无法映射 16,384,000 字节的面板资源。修复后由持有显存分配句柄的 NMGopFB 执行映射。NVAccel 核对原始设备、显示管线和映射是否仍有效。管线切换或资源失效时，旧映射会被拒绝。画面仍通过复制路径送到 AMD 内屏。

| 本机扩展 | 版本 | 参与的工作 |
| --- | --- | --- |
| NVAccel | 3.4.1 | 校验面板资源、显示管线和映射状态 |
| NMGopFB | 2.9 | 识别 AMD 内屏并使用面板持有的显存句柄 |
| NVRMFB | 3.4.1 | 提供与面板协作的帧缓冲和内存处理 |
| NVRMAGDC | 3.4.1 | 记录显示控制器和 GPU 的绑定关系 |

包内 `LibraryExtensions/` 是从 `/Library/Extensions` 读取的四个配套扩展。已将四个可执行文件的构建标识与重启后的内核集合记录核对，并与安装时的构建产物逐一比对。版本号沿用实装版本，仅凭版本号无法区分定制构建。

**这四个扩展依赖完整的 macOS 26 驱动栈。** 未附带 NVRM 主驱动、GPU 固件、图形框架、辅助内核集合、系统工具或自动安装器。请保留与原驱动匹配的恢复介质和外屏回退入口。不要将这些文件注入 OpenCore，也不要在没有匹配依赖和回退条件的系统上直接覆盖。恢复时必须让配套扩展与内核集合保持一致。

## 补丁与来源

基线为 [NullMoth nvidia-macos-driver v3.4.1](https://github.com/nullmoth/nvidia-macos-driver/tree/f2ca179bedcfb96eeff35aec2947648a434850c2)。在干净的上游源码目录内检查并应用补丁。下例假定补丁位于源码目录的上一级。

~~~sh
git apply --check ../FA608PM-Hybrid-v3.4.1.patch
git apply ../FA608PM-Hybrid-v3.4.1.patch
~~~

该补丁整合了本机修订源码中 23 处文件新增或修改，包含板型识别、面板路由、管线绑定、延迟发布和显存映射。对照上游 Git 对象核对过原始文件，补丁重放后 23 个文件与本机一致。构建依赖见[上游说明](https://github.com/nullmoth/nvidia-macos-driver/blob/v3.4.1/README.md#build-from-source)。构建时另需匹配的 NVIDIA 开源内核模块头文件与 macOS SDK。实装包保留原机 Info.plist 版本号，源码模板只在版本字段上与实装文件不同。本次未在 macOS 重编译或重装。

## 非商业许可

Required Notice: Copyright (c) 2026 NullMoth Systems (https://nullmothsystems.com)

保留 [PolyForm Noncommercial 1.0.0](LICENSE)、[上游声明](NOTICE)、[PrimeBridge 许可](licenses/PrimeBridge-LICENSE.txt)及 [NVIDIA 开源内核模块许可](licenses/NVIDIA-open-gpu-kernel-modules-COPYING.txt)。本机改动由本仓库整理，与上游官方发布版有差异。
