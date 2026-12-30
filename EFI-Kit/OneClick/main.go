package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const marker = "FA608PM-PRIVATE.txt"
const note = `FA608PM | OpenCore 1.0.9 | 私人副本

先试外屏：将本目录的 EFI 文件夹复制到空闲 FAT32 U 盘的 EFI 分区根目录。
已装好匹配的系统显卡驱动后，要使用双屏镜像，可改用 Hybrid 文件夹中的 EFI。
只取其中一份，不要把 Hybrid 文件夹一起放进 EFI。外屏先设置为 1920×1080 60 Hz。
两份使用共同的私人身份，请勿上传、分享或用在另一台机器上。

先保留可引导备份。接入外屏和 USB 鼠标，开机按 Esc 选择 UEFI U 盘。
这些文件不会自动写入 U 盘或修改内置引导。异常时关机拔掉 U 盘，回到原有引导。
这是 16 核 FA608PM、macOS 26.7.5 使用的特定配置，包含放宽系统保护的启动参数。
如果原来已有 Apple 服务身份，请先按说明迁移原有身份，不要用新值替换。
`

func folder(n int) string {
	if n == 1 {
		return "FA608PM-USB"
	}
	return fmt.Sprintf("FA608PM-USB-%d", n)
}

// Keep increasing the suffix even if the user has archived an older copy.
func destination(parent string, fresh bool) (out, last string, err error) {
	entries, err := os.ReadDir(parent)
	if err != nil {
		return "", "", errors.New("无法访问输出位置。请将套件解压到自己的本地目录。")
	}
	used := map[string]string{}
	for _, e := range entries {
		name := strings.ToUpper(e.Name())
		if strings.HasPrefix(name, "FA608PM-USB") {
			used[name] = e.Name()
		}
	}
	next := 1
	for n := 999; n > 0; n-- {
		name, ok := used[folder(n)]
		if !ok {
			continue
		}
		if next == 1 {
			next = n + 1
		}
		dir := filepath.Join(parent, name)
		st, e := os.Lstat(dir)
		if e != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			continue
		}
		if _, e := verified(filepath.Join(dir, marker), hash([]byte(note))); e == nil {
			last = dir
			break
		}
		for _, file := range []string{marker, "EFI/" + cfgName, "Hybrid/EFI/" + cfgName} {
			if _, e := os.Lstat(filepath.Join(dir, file)); !os.IsNotExist(e) && !fresh {
				return "", "", errors.New("同级目录已有来源不明或不完整的私人副本。请先备份，按说明迁移旧身份，或为新机器使用独立的空目录。")
			}
		}
	}
	if next > 999 {
		return "", "", errors.New("输出目录过多，请整理私人文件后重试。")
	}
	return filepath.Join(parent, folder(next)), last, nil
}

func reuse(last string, template []byte) (identity, error) {
	path := filepath.Join(last, "EFI", cfgName)
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Size() > 128<<10 {
		return identity{}, invalid
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return identity{}, invalid
	}
	id, err := previous(data, template)
	if err != nil {
		return identity{}, invalid
	}
	expected, err := personalize(template, id, "hybrid")
	if err != nil {
		return identity{}, invalid
	}
	if _, err = verified(filepath.Join(last, "Hybrid", "EFI", cfgName), hash(expected)); err != nil {
		return identity{}, invalid
	}
	return id, nil
}

func run(kit string, offline, fresh bool) (string, error) {
	fmt.Println("FA608PM  ·  一键生成私人 EFI  ·  OpenCore 1.0.9")
	fmt.Println("只生成文件，不写入磁盘引导。请勿分享生成后的 EFI。")
	fmt.Println("\n1/4  检查双击套件")
	m, err := load(kit)
	if err != nil {
		return "", err
	}
	for _, toolName := range []string{"macserial", "ocvalidate"} {
		if _, e := tool(kit, toolName); e != nil {
			return "", e
		}
	}
	parent := filepath.Dir(filepath.Dir(kit))
	out, last, err := destination(parent, fresh)
	if err != nil {
		return "", err
	}
	fmt.Println("2/4  补全并校验七组依赖")
	files, err := collect(kit, last, offline, m)
	if err != nil {
		return "", err
	}
	fmt.Println("3/4  在本地准备 MacBookPro16,2 机器身份")
	var id identity
	if last != "" && !fresh {
		id, err = reuse(last, files[cfgName])
		if err != nil {
			return "", errors.New("上次的外屏或双屏配置已变动，未更换身份。请先备份，再按说明迁移已有身份，或为新机器使用独立的空目录。")
		}
		fmt.Println("      已复用上次生成的身份")
	} else {
		id, err = generate(kit)
		if err != nil {
			return "", err
		}
		fmt.Println("      已生成新的三码和 ROM")
	}
	fmt.Println("4/4  逐份写入、回读并运行 ocvalidate 1.0.9")
	tmp, err := os.MkdirTemp(parent, ".fa608pm-")
	if err != nil {
		return "", errors.New("解压目录的上一级必须可写，请换到本地文件夹重试。")
	}
	defer os.RemoveAll(tmp)
	stage := filepath.Join(tmp, "FA608PM-USB")
	if err = writeEFI(stage, kit, "external", files, id); err != nil {
		return "", err
	}
	fmt.Println("      外屏版  158 个文件  通过")
	if err = writeEFI(filepath.Join(stage, "Hybrid"), kit, "hybrid", files, id); err != nil {
		return "", err
	}
	fmt.Println("      双屏版  158 个文件  通过")
	if err = os.WriteFile(filepath.Join(stage, marker), []byte(note), 0600); err != nil {
		return "", errors.New("无法保存说明文件")
	}
	if _, e := os.Lstat(out); !os.IsNotExist(e) {
		return "", errors.New("目标已存在，未覆盖。请勿同时运行多份。")
	}
	if err = os.Rename(stage, out); err != nil {
		return "", errors.New("无法保存目录。请确认权限及剩余空间。")
	}
	return out, nil
}

func main() {
	exe, e := os.Executable()
	if e != nil {
		fmt.Println("找不到一键工具所在目录。")
		os.Exit(1)
	}
	offline, fresh, noOpen := false, false, os.Getenv("FA608PM_TEST") == "1"
	for _, v := range os.Args[1:] {
		switch v {
		case "--offline":
			offline = true
		case "--fresh":
			fresh = true
		case "--no-open":
			noOpen = true
		default:
			fmt.Println("可用选项  --offline  --fresh  --no-open")
			os.Exit(2)
		}
	}
	out, err := run(filepath.Dir(exe), offline, fresh)
	if err != nil {
		fmt.Println("\n未完成。", err)
		os.Exit(1)
	}
	fmt.Println("\n生成成功，目录为", out)
	fmt.Println("首选 EFI（外屏）。已安装双屏驱动时也可选 Hybrid/EFI。")
	fmt.Println("只复制其中一份 EFI 到备用 FAT32 U 盘，按 Esc 试启动。")
	if !noOpen {
		var cmd *exec.Cmd
		if runtime.GOOS == "windows" {
			root := os.Getenv("SystemRoot")
			if !filepath.IsAbs(root) || strings.Contains(root, "..") {
				return
			}
			cmd = exec.Command(filepath.Join(root, "explorer.exe"), out)
		} else {
			cmd = exec.Command("/usr/bin/open", out)
		}
		if err := cmd.Start(); err == nil {
			_ = cmd.Process.Release()
		}
	}
}
