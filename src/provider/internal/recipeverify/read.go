package recipeverify

// 读交付包：把已经落盘的包读回来，供 Studio 展示与人工校验。
//
// 只读，不改包内任何东西。列表按 manifest 的时间倒序，包名即 catalog 里的 volume 名。

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// BundleSummary 是列表用的一条摘要。
type BundleSummary struct {
	Name         string `json:"name"`
	Recipe       string `json:"recipe"`
	GeneratedAt  string `json:"generated_at"`
	Progress     string `json:"progress"`
	Count        int    `json:"count"`
	ArtifactType string `json:"artifact_type"`
	Path         string `json:"path"`
	Size         int64  `json:"size"`
}

// BundleContent 是包内三份文件的原文：契约、数据、判定。
type BundleContent struct {
	Name     string          `json:"name"`
	Recipe   json.RawMessage `json:"recipe"`
	Dataset  json.RawMessage `json:"dataset"`
	Manifest json.RawMessage `json:"manifest"`
}

// ListBundles 扫描交付目录，按生成时间倒序返回；目录不存在时返回空列表而不是报错。
func ListBundles(deliveryDir, catalogDir string) ([]BundleSummary, error) {
	entries, err := os.ReadDir(deliveryDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []BundleSummary{}, nil
		}
		return nil, fmt.Errorf("读交付目录失败: %w", err)
	}

	volumes := loadRegistry(catalogDir)
	summaries := make([]BundleSummary, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".zip") {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".zip")
		content, err := ReadBundle(deliveryDir, name)
		if err != nil {
			// 单个包坏了不该拖垮整张列表，跳过并继续
			continue
		}
		var manifest Manifest
		if err := json.Unmarshal(content.Manifest, &manifest); err != nil {
			continue
		}
		var dataset Dataset
		if err := json.Unmarshal(content.Dataset, &dataset); err != nil {
			continue
		}
		info, statErr := entry.Info()
		summary := BundleSummary{
			Name:        name,
			Recipe:      manifest.Recipe,
			GeneratedAt: manifest.GeneratedAt,
			Progress:    manifest.Progress,
			Count:       dataset.Count,
			Path:        filepath.Join(deliveryDir, entry.Name()),
		}
		if statErr == nil {
			summary.Size = info.Size()
		}
		if volume, ok := volumes[name]; ok {
			summary.ArtifactType = volume.ArtifactType
			if summary.Recipe == "" {
				summary.Recipe = volume.Recipe
			}
		}
		summaries = append(summaries, summary)
	}

	sort.Slice(summaries, func(i, j int) bool { return summaries[i].GeneratedAt > summaries[j].GeneratedAt })
	return summaries, nil
}

// ReadBundle 读一个包的三份原文；名字带不带 .zip 都认。
func ReadBundle(deliveryDir, name string) (BundleContent, error) {
	name = strings.TrimSuffix(name, ".zip")
	if name == "" || strings.ContainsAny(name, `/\`) {
		return BundleContent{}, fmt.Errorf("非法的包名: %q", name)
	}
	path := filepath.Join(deliveryDir, name+".zip")
	reader, err := zip.OpenReader(path)
	if err != nil {
		return BundleContent{}, fmt.Errorf("打开交付包失败: %w", err)
	}
	defer reader.Close()

	content := BundleContent{Name: name}
	for _, file := range reader.File {
		opened, err := file.Open()
		if err != nil {
			return BundleContent{}, err
		}
		raw := make([]byte, 0, file.UncompressedSize64)
		buf := make([]byte, 32*1024)
		for {
			n, readErr := opened.Read(buf)
			raw = append(raw, buf[:n]...)
			if readErr != nil {
				break
			}
		}
		opened.Close()
		switch file.Name {
		case bundleContractFile:
			content.Recipe = raw
		case bundleDatasetFile:
			content.Dataset = raw
		case bundleManifestFile:
			content.Manifest = raw
		}
	}
	if len(content.Dataset) == 0 || len(content.Manifest) == 0 {
		return BundleContent{}, fmt.Errorf("交付包 %s 缺 dataset 或 manifest", name)
	}
	return content, nil
}

func loadRegistry(catalogDir string) map[string]Volume {
	volumes := map[string]Volume{}
	raw, err := os.ReadFile(filepath.Join(catalogDir, "registry.json"))
	if err != nil {
		return volumes
	}
	_ = json.Unmarshal(raw, &volumes)
	return volumes
}
