# FA608PM 一键生成 EFI

**[下载 FA608PM-OneClick.zip](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/releases/download/efi-1.0.9-r2/FA608PM-OneClick.zip)**　[发布页与 SHA-256](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/releases/tag/efi-1.0.9-r2)　[核对机型](../README.md)

适用于华硕天选 6 Pro **FA608PM、Ryzen 9 8940HX（16 核）、RTX 5060 Laptop + Radeon 610M**。原机系统为 macOS Tahoe 26.7.5（25G450），内核为 `25.6.0`。S1 无线驱动针对 RTL8852CE `10EC:C852 / 105B:E110 / Rev 01`。其他 CPU、系统版本和网卡需要单独核对。

> 请先备份可用引导，准备外屏和 USB 鼠标。触控板处于隔离状态，蓝牙配对和音频仍待确认。配置保留了原机放宽的系统保护选项，包括 `SecureBootModel=Disabled`、部分 SIP 与 AMFI 设置。[使用前了解风险](../README.md#1-核对硬件和系统)。已有三码请先看[身份迁移](#已有自己的三码怎么办)。

## 下载后双击

1. 下载上面的 **`FA608PM-OneClick.zip`**。GitHub 自动生成的 `Source code` 和 `Code → Download ZIP` 只供阅读和编译，缺少双击版程序。
2. 每台机器单独建立一个空的本地私人文件夹，完整解压。打开能同时看到两个启动脚本、`先读我.txt` 和 `Kit` 的目录。不要直接在压缩包内运行。
3. 根据当前运行的系统，双击下表中的一个文件。无需 Python、Go、管理员权限或单独下载三码工具。首次运行需要连接 GitHub，等待两份配置都显示通过。

| 当前系统 | 双击文件 |
| --- | --- |
| Windows 10 / 11 x64 | **`Windows-一键生成.cmd`** |
| macOS 13 或更新的 x86_64 系统 | **`macOS-一键生成.command`** |

工具完成后尝试打开输出目录。如果没有自动打开，请在 `FA608PM-OneClick` 文件夹旁查找 `FA608PM-USB`。

~~~text
私人工作目录/
├── FA608PM-OneClick/        原始套件，可保留
└── FA608PM-USB/             私人输出，切勿分享
    ├── EFI/                 首次测试用这份，接外屏
    ├── Hybrid/
    │   └── EFI/             已有配套驱动时测试双屏
    └── FA608PM-PRIVATE.txt  试启动说明和复用标记，请保留
~~~

## 用备用 U 盘试启动

只选一份 **`EFI` 文件夹**。首次使用 `FA608PM-USB/EFI`，复制到备用 U 盘的 FAT32 引导分区根目录。确认能看到 `EFI/BOOT/BOOTx64.efi` 和 `EFI/OC/config.plist`。不要复制整个 `FA608PM-USB`，也不要嵌套成 `EFI/EFI`。

接上外屏和 USB 鼠标，保持开盖，开机按 **Esc**，选择 U 盘的 UEFI 入口。在 OpenCore 菜单选择已有 macOS 系统卷，倒计时为 **30 秒**。遇到黑屏或卡住时，关机并拔下测试 U 盘，恢复原有引导。

外屏版使用 `-nmgopfboff`。双屏版使用 `nmhybrid=1`，需先在 macOS 装好[四个匹配的图形驱动和辅助内核集合](../../Display/)。改用 `Hybrid/EFI` 时也只复制其中的 `EFI`。原机以外屏为主屏，1920 × 1080、60 Hz 镜像可用。180 Hz 曾出现内屏延迟。

本工具只在工作目录生成文件，不挂载或覆写引导分区，不改 Windows 启动顺序、BCD 或 NVRAM，不安装系统驱动，也不制作 macOS 系统安装盘。

## 已有自己的三码怎么办

如果这台机器已经有可用的 `MacBookPro16,2` 身份，尤其是已登录 Apple 服务时，**保留原来的四项值**。双击工具不会扫描内置 EFI 或从其他配置中主动导入。请使用[手动版的 `--identity` 迁移步骤](../README.md#手动版与已有身份迁移)，从自己备份的 `config.plist` 读取 `SystemSerialNumber`、`MLB`、`SystemUUID` 和 `ROM`。切换显示模式时也应使用同一套身份。

首次双击时，随包的 OpenCore `macserial` 按 `MacBookPro16,2` 在本机生成序列号和主板序列号。程序再使用系统随机数生成 UUID v4 和 6 字节本地管理的单播 ROM。两份配置共用这四项值。工具不向 Apple 查询序列号归属，不保证序列号未被使用或 Apple 服务可用。

同一台机器重复运行，请保留整份私人输出和说明文件。工具按编号查找同一父目录中最近的完整输出，复核两份配置，再沿用身份并另存为 `FA608PM-USB-2`、`FA608PM-USB-3` 等。删除全部输出或换到新的空目录会生成新身份。**不要把不同机器的套件和输出放在同一父目录**。不要公开私人目录、配置、日志或带有三码的截图。

## 遇到问题

| 现象 | 处理方法 |
| --- | --- |
| 找不到 Kit、程序或权限不足 | 将整个 ZIP 解压至路径较短、可读写的本地文件夹。macOS 建议用自带的归档实用工具，保留可执行权限 |
| 系统提示未知发布者或无法验证 | 发行程序未签名，macOS 版未经公证。先对照发布页 `SHA256SUMS`，检查来源和源码。无法确认时停止运行，不要关闭系统防护。[Apple 安全提示](https://support.apple.com/102445) |
| 某个依赖下载失败 | 工具自动重试两次。请检查 GitHub 连接，或按[清单](../sources.json)的 `url` 下载 7 个原始 ZIP，按 `name` 命名放入 `Kit/Cache/`，保留压缩格式后重新双击 |
| 提示原配置变动或缺失 | 先备份已有 EFI。恢复原有两份配置及说明，或用手动版迁移自己的身份。不要为处理下载错误而更换三码 |
| 找不到 macOS、黑屏或无线未加载 | 查看[机型排障说明](../README.md#5-模式和故障处理)，先使用原有引导恢复 |

校验下载包时，可在 Windows PowerShell 使用 `Get-FileHash .\FA608PM-OneClick.zip -Algorithm SHA256`，macOS 使用 `shasum -a 256 FA608PM-OneClick.zip`，与[发布校验文件](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/releases/download/efi-1.0.9-r2/SHA256SUMS)中同名文件的值比较。

## 校验范围与构建

内置 79 个脱敏模板文件，从 7 个固定上游归档补齐 79 个文件。优先复用通过 SHA-256 校验的已有组件和本地缓存。仅请求已列出的公开依赖，不发送私人配置。工具检查清单、辅助程序、归档、解压内容和写入结果的 SHA-256。每份 EFI 含 158 个文件、29 项启用的 Kext，分别用 OpenCore 1.0.9 的 `ocvalidate` 检查。程序在临时目录完成校验，再保存到新的私人目录。

已在 Windows x64 从 ZIP 测试首次联网、离线补全、重复运行、身份一致性和损坏文件拦截。macOS 版已交叉编译并核对脚本和执行权限，尚未在 macOS 实机运行。校验通过不保证其他同型号机器能够启动。

高级用户可直接运行 `Kit/FA608PM.exe` 或 `./Kit/FA608PM-macOS`。`--offline` 只使用已有组件和缓存，`--no-open` 不弹出文件管理器。`--fresh` 明确生成一套新身份，应仅用于新机器的独立目录。

<details>
<summary>从源码构建一键版</summary>

使用完整 Git 检出，在 `EFI-Kit/OneClick` 中执行。发行包采用 Go 1.27.5 标准库，打包阶段需要 Git 和 Python 3。先将[匹配的 OpenCore DEBUG 归档](https://github.com/dortania/build-repo/releases/download/OpenCorePkg-6d8490d/OpenCore-1.0.9-DEBUG.zip)保存到本目录。打包脚本会验证原始归档和模板。

~~~sh
go test ./...
go vet ./...
mkdir -p build
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-s -w" -o build/FA608PM.exe .
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-s -w" -o build/FA608PM-macOS .
python3 package.py --bin build --oc OpenCore-1.0.9-DEBUG.zip --goroot "$(go env GOROOT)" --out FA608PM-OneClick.zip
~~~

`macserial` 和 `ocvalidate` 取自 [OpenCorePkg 6d8490d](https://github.com/acidanthera/OpenCorePkg/tree/6d8490d3236ad27d5b39063e0ebb55a79272d7a4/Utilities)。[驱动源码](https://github.com/RivYayoi/FA608PM-Hackintosh-Drivers/releases/download/efi-1.0.9-r2/FA608PM-EFI-Sources.zip)与[组件来源和许可](../ORIGINS.md)另附。包内 `Kit/Licenses` 保留第三方声明及 Go 许可。含限非商业用途的 1401 工具。

Required Notice: Copyright (c) 2026 NullMoth Systems (https://nullmothsystems.com)
</details>
