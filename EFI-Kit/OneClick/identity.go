package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

type identity struct{ serial, board, uuid, rom string }

var pair = regexp.MustCompile(`^([A-Z0-9]{12})[ \t]*\|[ \t]*([A-Z0-9]{17})$`)
var canonical = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
var invalid = errors.New("机器身份校验失败。请保留原有私人配置，检查说明后再试。")

func (i identity) valid() bool {
	raw, err := base64.StdEncoding.DecodeString(i.rom)
	return err == nil && len(raw) == 6 && !bytes.Equal(raw, make([]byte, 6)) &&
		!bytes.Equal(raw, bytes.Repeat([]byte{255}, 6)) &&
		pair.MatchString(i.serial+"|"+i.board) && canonical.MatchString(i.uuid) &&
		i.uuid != "00000000-0000-0000-0000-000000000000" &&
		!strings.EqualFold(i.uuid, "ffffffff-ffff-ffff-ffff-ffffffffffff")
}

func tool(kit, name string) (string, error) {
	hashes := map[string]string{
		"macserial.exe":  "8007b18308a9d610d9796621008f687b913c77b83a36514886f65dfa93b09338",
		"ocvalidate.exe": "7039edf621b2288596022b7e1dba6bfd600dde08f719d9e13d3c3570216947a1",
		"macserial":      "54dcbd20da6d06e88d3711fbc31e4f1f504dfadda490c4cb88a43c7c82491ac3",
		"ocvalidate":     "a238a0ee9ed0abeb83bd2d26bcb6980ccff31b31db6ef0f74051312189808b51",
	}
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join(kit, name)
	if _, err := verified(path, hashes[name]); err != nil {
		return "", fmt.Errorf("找不到经过校验的 %s。请完整解压官方发布的套件。", name)
	}
	return path, nil
}

func generate(kit string) (identity, error) {
	program, err := tool(kit, "macserial")
	if err != nil {
		return identity{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	// Always name the model. Never invoke the hardware-inspection mode.
	cmd := exec.CommandContext(ctx, program, "-m", "MacBookPro16,2", "-n", "32")
	cmd.Dir = kit
	output, err := cmd.Output()
	if err != nil {
		return identity{}, errors.New("macserial 未能运行，请检查系统是否允许打开所附 OpenCore 工具。")
	}
	rows := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(rows) != 32 {
		return identity{}, invalid
	}
	var seed [23]byte
	if _, err = rand.Read(seed[:]); err != nil {
		return identity{}, errors.New("系统随机数不可用。")
	}
	fields := pair.FindStringSubmatch(strings.TrimSpace(rows[int(seed[22])%32]))
	if len(fields) != 3 {
		return identity{}, invalid
	}
	seed[6] = seed[6]&15 | 64
	seed[8] = seed[8]&63 | 128
	seed[16] = seed[16]&0xfc | 2 // locally administered, unicast
	id := identity{fields[1], fields[2], fmt.Sprintf("%X-%X-%X-%X-%X", seed[:4], seed[4:6], seed[6:8], seed[8:10], seed[10:16]), base64.StdEncoding.EncodeToString(seed[16:22])}
	if !id.valid() {
		return identity{}, invalid
	}
	return id, nil
}

// The template is SHA-256 pinned before use. Change only the four empty
// fields and the one boot-args string, leaving all other plist bytes intact.
func personalize(t []byte, i identity, mode string) ([]byte, error) {
	if !i.valid() || (mode != "external" && mode != "hybrid") {
		return nil, invalid
	}
	config := string(t)
	for key, val := range map[string]string{"MLB": i.board, "SystemSerialNumber": i.serial, "SystemUUID": i.uuid} {
		prefix := "<key>" + key + "</key>\n\t\t\t<string>"
		match := prefix + "</string>"
		if strings.Count(config, match) != 1 {
			return nil, invalid
		}
		config = strings.Replace(config, match, prefix+val+"</string>", 1)
	}
	rom := "<key>ROM</key>\n\t\t\t<data>\n\t\t\t"
	if strings.Count(config, rom+"AAAAAAAA\n") != 1 {
		return nil, invalid
	}
	config = strings.Replace(config, rom+"AAAAAAAA\n", rom+i.rom+"\n", 1)
	key := "<key>boot-args</key>\n\t\t\t\t<string>"
	a, rest, ok := strings.Cut(config, key)
	if !ok {
		return nil, invalid
	}
	args, b, ok := strings.Cut(rest, "</string>")
	if !ok {
		return nil, invalid
	}
	flag := "-nmgopfboff"
	if mode == "hybrid" {
		flag = "nmhybrid=1"
	}
	return []byte(a + key + args + " " + flag + "</string>" + b), nil
}

// Accept only this tool's byte-for-byte output, not an arbitrary nearby plist.
func previous(data, t []byte) (identity, error) {
	capture := func(key, kind string) string {
		rx := regexp.MustCompile("<key>" + key + "</key>\\s*<" + kind + ">\\s*([a-zA-Z0-9+/=-]+)\\s*</" + kind + ">")
		v := rx.FindSubmatch(data)
		if len(v) != 2 {
			return ""
		}
		return string(v[1])
	}
	i := identity{capture("SystemSerialNumber", "string"), capture("MLB", "string"), capture("SystemUUID", "string"), capture("ROM", "data")}
	expected, err := personalize(t, i, "external")
	if err != nil || !bytes.Equal(expected, data) {
		return identity{}, invalid
	}
	return i, nil
}

func validate(kit, oc string) error {
	path, err := tool(kit, "ocvalidate")
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "config.plist")
	cmd.Dir = oc
	log, err := cmd.CombinedOutput()
	if err != nil || !bytes.Contains(log, []byte("No issues found.")) {
		return errors.New("ocvalidate 1.0.9 未通过。请检查工具权限并使用原版模板。")
	}
	return nil
}
