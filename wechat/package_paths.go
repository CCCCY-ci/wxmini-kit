package wechat

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func directoryError(err error) error {
	if err != nil {
		return err
	}
	return fmt.Errorf("路径不是目录")
}

// RankPackagePaths compares package timestamps without opening the archives.
func RankPackagePaths(result PathScanResult) PathScanResult {
	latest := make(map[string]time.Time)
	result.PackageCounts = make(map[string]map[string]int)
	for _, root := range result.Paths {
		counts := make(map[string]int)
		result.PackageCounts[root] = counts
		entries, err := os.ReadDir(root)
		if err != nil {
			result.Logs += err.Error() + "\n"
			continue
		}
		for _, entry := range entries {
			id := entry.Name()
			if !entry.IsDir() || !reWxId.MatchString(id) {
				continue
			}
			counts[id] = 0
			err := filepath.WalkDir(filepath.Join(root, id), func(p string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() || !strings.HasSuffix(p, ".wxapkg") {
					return nil
				}
				info, err := d.Info()
				if err != nil {
					return err
				}
				counts[id]++
				if info.ModTime().After(latest[root]) {
					latest[root] = info.ModTime()
				}
				return nil
			})
			if err != nil {
				delete(counts, id)
				result.Logs += err.Error() + "\n"
			}
		}
	}
	sort.SliceStable(result.Paths, func(i, j int) bool { return latest[result.Paths[i]].After(latest[result.Paths[j]]) })
	for _, root := range result.Paths {
		if t := latest[root]; !t.IsZero() {
			result.Logs += fmt.Sprintf("最近更新 %s  %s\n", t.Local().Format("2006-01-02 15:04:05"), root)
		}
	}
	return result
}
