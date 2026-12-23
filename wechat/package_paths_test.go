package wechat

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestGamePackagePaths(t *testing.T) {
	const id = "wx0123456789abcdef"
	old, current := t.TempDir(), t.TempDir()
	config := "{\"subPackages\":[{\"root\":\"wasmcode/\"}]}"
	add := func(root, archive, name, content string, stamp int64) {
		t.Helper()
		dir := filepath.Join(root, id, "42")
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		data, _ := largeEntryArchive(t, name, []byte(content))
		p := filepath.Join(dir, archive+".wxapkg")
		if err := os.WriteFile(p, data, 0600); err != nil {
			t.Fatal(err)
		}
		tm := time.Unix(stamp, 0)
		if err := os.Chtimes(p, tm, tm); err != nil {
			t.Fatal(err)
		}
	}
	add(old, "old", "/old.js", "old", 100)
	add(current, "main", "/app-config.json", config, 200)
	add(current, "game", "/game.js", "game", 200)
	add(current, "_wasmcode_", "/wasmcode/game.wasm.br", "binary", 300)
	result := RankPackagePaths(PathScanResult{Paths: []string{old, current}})
	if result.Paths[0] != current || result.PackageCounts[old][id] != 1 || result.PackageCounts[current][id] != 3 {
		t.Fatal(result)
	}
	items, err := ScanWxapkgItem(result.Paths[0], true)
	if err != nil || len(items) != 1 || len(items[0].WxapkgFilePaths) != 3 {
		t.Fatal(items, err)
	}
	out := t.TempDir()
	NewUnpacker(&items[0], &UnpackOptions{OutputDir: out, SavePath: out}).UnpackWithStatusCallback(nil)
	if items[0].UnpackStatus != StatusTypeFinished || strings.Count(items[0].PackageLog, "写出 1 项") != 3 {
		t.Fatal(items[0])
	}
	for name, want := range map[string]string{"app-config.json": config, "wasmcode/game.wasm.br": "binary"} {
		got, err := os.ReadFile(filepath.Join(out, name))
		if err != nil || string(got) != want {
			t.Fatal(name, string(got), err)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "old.js")); !os.IsNotExist(err) {
		t.Fatal("mixed package roots")
	}
}

func TestConfigCleanupRequiresSuccessfulRestore(t *testing.T) {
	for _, tc := range []struct {
		name, config string
		keep         bool
	}{
		{"app", "{\"pages\":[\"pages/index\"]}", false},
		{"invalid", "{", true},
		{"manifest", "{}", true},
		{"game", "{\"pages\":[]}", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := largeEntryUnpacker(t)
			root := u.item.UnpackSavePath
			files := map[string]string{"app-config.json": tc.config, "app-service.js": "// runtime", "app-config-1.json": "other"}
			if tc.name == "invalid" {
				files["app.json"] = "stale"
			}
			if tc.name == "manifest" {
				files["game.json"] = "{}"
			}
			if tc.name == "game" {
				files["game.js"] = "game"
			}
			for name, data := range files {
				if err := os.WriteFile(filepath.Join(root, name), []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			u.restoreUnpackedSources()
			data, err := os.ReadFile(filepath.Join(root, "app-config.json"))
			if tc.keep {
				if err != nil || string(data) != tc.config {
					t.Fatal(err, string(data))
				}
			} else if !os.IsNotExist(err) {
				t.Fatal("config not cleaned")
			}
			if _, err := os.Stat(filepath.Join(root, "app-config-1.json")); err != nil {
				t.Fatal(err)
			}
			if !tc.keep {
				if _, err := os.Stat(filepath.Join(root, "app.json")); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
