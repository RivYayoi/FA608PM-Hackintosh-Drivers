package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const lockHash = "6333497efe16b9b8659c7bdd5e46a5cd357ac774c540a0d77d9d565dfa43a384"
const cfgName = "OC/config.plist"

type archive struct {
	Name, URL, SHA256 string
	Members           map[string]string
}
type manifest struct {
	Files    map[string]string
	Archives []archive
}
type payload map[string][]byte

func hash(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}
func verified(path, pin string) ([]byte, error) {
	fi, err := os.Lstat(path)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > 40<<20 {
		return nil, errors.New("文件不存在或大小异常")
	}
	data, err := os.ReadFile(path)
	if err != nil || hash(data) != pin {
		return nil, errors.New("文件校验失败")
	}
	return data, nil
}
func load(kit string) (manifest, error) {
	var m manifest
	raw, err := verified(filepath.Join(kit, "sources.json"), lockHash)
	if err != nil || json.Unmarshal(raw, &m) != nil || len(m.Files) != 158 || len(m.Archives) != 7 {
		return manifest{}, errors.New("清单损坏，请完整解压一键版 ZIP。")
	}
	for n := range m.Files {
		if !filepath.IsLocal(n) || strings.Contains(n, `\`) || strings.Contains(n, "..") {
			return manifest{}, errors.New("清单路径无效")
		}
	}
	return m, nil
}
func fetch(a archive) ([]byte, error) {
	site, err := url.Parse(a.URL)
	if err != nil || site.Scheme != "https" || (site.Host != "github.com" && site.Host != "raw.githubusercontent.com" && site.Host != "codeload.github.com") {
		return nil, errors.New("无效的依赖来源")
	}
	cl := http.Client{Timeout: 60 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) > 7 {
			return errors.New("无法安全重定向")
		}
		return nil
	}}
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			fmt.Printf("      正在重试 %d/2\n", attempt)
			time.Sleep(time.Duration(attempt) * time.Second)
		}
		resp, e := cl.Get(a.URL)
		if e != nil {
			continue
		}
		b, readErr := io.ReadAll(io.LimitReader(resp.Body, 40<<20))
		resp.Body.Close()
		if readErr == nil && resp.StatusCode == 200 && hash(b) == a.SHA256 {
			return b, nil
		}
	}
	return nil, fmt.Errorf("未能获取通过校验的 %s。请检查 GitHub 连接或将原始压缩包放入 Kit/Cache 后重试。", a.Name)
}
func extract(a archive, data []byte, m manifest, files payload) error {
	if hash(data) != a.SHA256 {
		return errors.New("压缩包摘要不匹配")
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	for n, member := range a.Members {
		f, e := z.Open(member)
		if e != nil {
			return e
		}
		b, e := io.ReadAll(io.LimitReader(f, 20<<20))
		f.Close()
		if e != nil {
			return e
		}
		if n == "OC/Kexts/VoodooI2CHID.kext/Contents/Info.plist" {
			tag := []byte("<string>PNP0C50</string>")
			b = bytes.Replace(b, tag, []byte("<string>PNP0C50</string>\n\t\t\t\t<key>i2cAddress</key>\n\t\t\t\t<integer>21</integer>"), 1)
		}
		if hash(b) != m.Files[n] {
			return fmt.Errorf("解压后内容不匹配 %s", n)
		}
		files[n] = b
	}
	return nil
}
func collect(kit, last string, offline bool, m manifest) (payload, error) {
	files := payload{}
	required := map[string]bool{}
	for _, a := range m.Archives {
		for n := range a.Members {
			required[n] = true
		}
	}
	for n, pin := range m.Files {
		if required[n] {
			continue
		}
		b, e := verified(filepath.Join(kit, "EFI", n), pin)
		if e != nil {
			return nil, fmt.Errorf("模板文件缺失或已修改 %s，请重新完整解压。", n)
		}
		files[n] = b
	}
	for index, a := range m.Archives {
		fmt.Printf("  [%d/%d] %s", index+1, len(m.Archives), a.Name)
		if last != "" {
			for n := range a.Members {
				if b, e := verified(filepath.Join(last, "EFI", n), m.Files[n]); e == nil {
					files[n] = b
				}
			}
			ok := true
			for n := range a.Members {
				if files[n] == nil {
					ok = false
					break
				}
			}
			if ok {
				fmt.Println("  已复用")
				continue
			}
		}
		cache := filepath.Join(kit, "Cache", a.Name)
		data, e := verified(cache, a.SHA256)
		if e != nil {
			if offline {
				fmt.Println()
				return nil, fmt.Errorf("缺少有效的离线文件 %s", a.Name)
			}
			fmt.Println("  正在下载")
			data, e = fetch(a)
			if e != nil {
				return nil, e
			}
		} else {
			fmt.Println("  已读取缓存")
		}
		if e = extract(a, data, m, files); e != nil {
			return nil, e
		}
	}
	if len(files) != len(m.Files) {
		return nil, errors.New("补全结果缺少文件")
	}
	return files, nil
}
func writeEFI(dir, kit, mode string, files payload, id identity) error {
	cfg, err := personalize(files[cfgName], id, mode)
	if err != nil {
		return err
	}
	for n, data := range files {
		if n == cfgName {
			data = cfg
		}
		path := filepath.Join(dir, "EFI", n)
		if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
			return errors.New("创建目录失败，请换到可写且路径较短的本地目录。")
		}
		perm := os.FileMode(0600)
		if strings.Contains(n, "/MacOS/") || strings.HasSuffix(n, ".efi") {
			perm = 0700
		}
		if e := os.WriteFile(path, data, perm); e != nil {
			return fmt.Errorf("写入失败 %s，请检查剩余空间和权限。", n)
		}
		if _, e := verified(path, hash(data)); e != nil {
			return fmt.Errorf("回读校验失败 %s", n)
		}
	}
	return validate(kit, filepath.Join(dir, "EFI", "OC"))
}
