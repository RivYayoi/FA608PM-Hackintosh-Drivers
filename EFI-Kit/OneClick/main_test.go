package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func put(t *testing.T, dir, name string, data []byte) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestTwoModesAndReuse(t *testing.T) {
	m, err := load("..")
	if err != nil {
		t.Fatal(err)
	}
	template, err := verified(filepath.Join("..", "..", "EFI", cfgName), m.Files[cfgName])
	if err != nil {
		t.Fatal(err)
	}
	id := identity{"TESTONLY0000", "TESTONLY000000000", "11111111-1111-4111-8111-111111111111", "AgAAAAAB"}
	base := t.TempDir()
	dir := filepath.Join(base, folder(3))
	put(t, dir, marker, []byte(note))
	for mode, path := range map[string]string{"external": "EFI/", "hybrid": "Hybrid/EFI/"} {
		cfg, e := personalize(template, id, mode)
		if e != nil {
			t.Fatal(e)
		}
		if bytes.Contains(cfg, []byte("nmhybrid=1")) != (mode == "hybrid") ||
			bytes.Contains(cfg, []byte("-nmgopfboff")) != (mode == "external") {
			t.Fatal("wrong boot args")
		}
		put(t, dir, path+cfgName, cfg)
	}
	out, last, err := destination(base, false)
	if err != nil || out != filepath.Join(base, folder(4)) || last != dir {
		t.Fatal("numbering gap")
	}
	got, err := reuse(last, template)
	if err != nil || got != id {
		t.Fatal("identity not kept")
	}
	put(t, dir, "Hybrid/EFI/"+cfgName, template)
	if _, e := reuse(last, template); e == nil {
		t.Fatal("accepted divergent config")
	}
	put(t, dir, marker, []byte("unknown"))
	if _, _, e := destination(base, false); e == nil {
		t.Fatal("accepted damaged marker")
	}
}

func TestBadInputs(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "sources.json", []byte("{}"))
	if _, err := load(dir); err == nil {
		t.Fatal("accepted changed manifest")
	}
	if _, err := tool(dir, "macserial"); err == nil {
		t.Fatal("accepted missing tool")
	}
	if _, err := personalize(nil, identity{}, "external"); err == nil {
		t.Fatal("accepted blank identity")
	}
	if _, err := previous([]byte("data"), nil); err == nil {
		t.Fatal("accepted unrelated config")
	}
}
