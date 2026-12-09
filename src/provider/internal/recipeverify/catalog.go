package recipeverify

// catalog 登记：把交付包写进 registry.json。
//
// 口径与 CLI（qtcloud-data catalog add）共用同一份 registry.json：键是 volume 名，值是 volume 记录。
// 改字段时两边要一起改——Rust 侧在 src/cli 的 implementation/catalog.rs。

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Volume 是 catalog 里的一条数据卷记录，字段与 registry.json 保持一致。
type Volume struct {
	Name         string `json:"name"`
	Path         string `json:"path"`
	Size         int64  `json:"size"`
	ReceivedAt   string `json:"received_at"`
	Provider     string `json:"provider,omitempty"`
	Source       string `json:"source,omitempty"`
	Status       string `json:"status"`
	ArtifactType string `json:"artifact_type"`
	Recipe       string `json:"recipe,omitempty"`
}

// CatalogDir 解析 catalog 目录：CATALOG_DIR > DATA_ROOT/catalog > .quanttide/data/catalog。
func CatalogDir() string {
	if dir := os.Getenv("CATALOG_DIR"); dir != "" {
		return dir
	}
	if root := os.Getenv("DATA_ROOT"); root != "" {
		return filepath.Join(root, "catalog")
	}
	return filepath.Join(".quanttide", "data", "catalog")
}

// RegisterVolume 把一个交付包登记成数据卷；已存在同名则覆盖。
func RegisterVolume(catalogDir string, volume Volume) error {
	if err := os.MkdirAll(catalogDir, 0o755); err != nil {
		return fmt.Errorf("创建 catalog 目录失败: %w", err)
	}
	path := filepath.Join(catalogDir, "registry.json")
	entries := map[string]Volume{}
	if raw, err := os.ReadFile(path); err == nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, &entries); err != nil {
			return fmt.Errorf("registry.json 读不懂，拒绝覆盖: %w", err)
		}
	}
	entries[volume.Name] = volume

	raw, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return fmt.Errorf("写入 registry 临时文件失败: %w", err)
	}
	return os.Rename(tmp, path)
}

// VolumeOf 用交付包造一条 catalog 记录：来源记成验证方与认领，配方绑在 recipe 上。
func VolumeOf(bundle Bundle, recipe, claimID string, now time.Time) Volume {
	return Volume{
		Name:         bundle.Name,
		Path:         bundle.Path,
		Size:         bundle.Size,
		ReceivedAt:   now.UTC().Format("2006-01-02 15:04:05"),
		Provider:     Verifier,
		Source:       "claim:" + claimID,
		Status:       "received",
		ArtifactType: bundle.ArtifactType(),
		Recipe:       recipe,
	}
}
