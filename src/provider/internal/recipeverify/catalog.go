package recipeverify

// catalog 登记：把交付包写进持久层的 catalog/registry.json。
//
// 口径与 CLI（qtcloud-data catalog add）共用同一份 registry.json：键是 volume 名，值是 volume 记录。
// 改字段时两边要一起改——Rust 侧在 src/cli 的 implementation/catalog.rs。

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/quanttide/qtcloud-data-provider/internal/store"
)

// registryKey 是 catalog 登记表在持久层里的 key。
const registryKey = "catalog/registry.json"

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

// RegisterVolume 把一个交付包登记成数据卷；已存在同名则覆盖。
func RegisterVolume(objs store.Objects, volume Volume) error {
	entries := map[string]Volume{}
	raw, err := objs.Get(registryKey)
	if err != nil {
		return fmt.Errorf("读 registry 失败: %w", err)
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &entries); err != nil {
			return fmt.Errorf("registry.json 读不懂，拒绝覆盖: %w", err)
		}
	}
	entries[volume.Name] = volume

	out, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	return objs.Put(registryKey, out)
}

// loadRegistry 读 catalog 的登记表；读不到就当没有。
func loadRegistry(objs store.Objects) map[string]Volume {
	volumes := map[string]Volume{}
	raw, err := objs.Get(registryKey)
	if err != nil || len(raw) == 0 {
		return volumes
	}
	_ = json.Unmarshal(raw, &volumes)
	return volumes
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
