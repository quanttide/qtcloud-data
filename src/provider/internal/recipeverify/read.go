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
	// 先收档案里的定稿目录：同一配方有定稿时，它的历轮 zip 只是留档，不进列表
	finalized := map[string]bool{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if summary, ok := summaryFromDir(deliveryDir, entry.Name(), volumes); ok {
			summaries = append(summaries, summary)
			finalized[summary.Recipe] = true
		}
	}
	for _, entry := range entries {
		// 两种形态都认：<包名>.zip 是每轮留档，<slug>/ 目录是档案里的定稿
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
		if finalized[manifest.Recipe] {
			// 这条配方已有定稿目录，zip 只是历史留档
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

// summaryFromDir 把档案里的定稿目录读成一条摘要；目录里没 manifest 就不算。
func summaryFromDir(deliveryDir, slug string, volumes map[string]Volume) (BundleSummary, bool) {
	content, err := ReadBundle(deliveryDir, slug)
	if err != nil {
		return BundleSummary{}, false
	}
	var manifest Manifest
	if json.Unmarshal(content.Manifest, &manifest) != nil {
		return BundleSummary{}, false
	}
	var dataset Dataset
	if json.Unmarshal(content.Dataset, &dataset) != nil {
		return BundleSummary{}, false
	}
	name := manifest.Bundle
	if name == "" {
		name = slug
	}
	summary := BundleSummary{
		Name:        slug,
		Recipe:      manifest.Recipe,
		GeneratedAt: manifest.GeneratedAt,
		Progress:    manifest.Progress,
		Count:       dataset.Count,
		Path:        filepath.Join(deliveryDir, slug),
	}
	if volume, ok := volumes[name]; ok {
		summary.ArtifactType = volume.ArtifactType
	}
	if summary.Recipe == "" {
		summary.Recipe = slug
	}
	if summary.ArtifactType == "" {
		// 档案目录里的定稿：判定全通过即交付，否则仍算预审
		if strings.HasPrefix(manifest.Progress, "") {
			summary.ArtifactType = ArtifactPreReview
			if isAllPassed(manifest.Judgments) {
				summary.ArtifactType = ArtifactFinalDelivery
			}
		}
	}
	return summary, true
}

func isAllPassed(judgments []Judgment) bool {
	if len(judgments) == 0 {
		return false
	}
	for _, judgment := range judgments {
		if !judgment.Passed {
			return false
		}
	}
	return true
}

// ReadBundle 读一个包的三份原文；zip 与档案里的定稿目录都认。
func ReadBundle(deliveryDir, name string) (BundleContent, error) {
	name = strings.TrimSuffix(name, ".zip")
	if name == "" || strings.ContainsAny(name, `/\`) {
		return BundleContent{}, fmt.Errorf("非法的包名: %q", name)
	}
	if content, err := readBundleDir(deliveryDir, name); err == nil {
		return content, nil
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

// readBundleDir 读档案里的定稿目录（contract.json / dataset.json / manifest.json）。
func readBundleDir(deliveryDir, slug string) (BundleContent, error) {
	dir := filepath.Join(deliveryDir, slug)
	content := BundleContent{Name: slug}
	pairs := map[string]*json.RawMessage{
		bundleContractFile: &content.Recipe,
		bundleDatasetFile:  &content.Dataset,
		bundleManifestFile: &content.Manifest,
	}
	for file, target := range pairs {
		raw, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			return BundleContent{}, err
		}
		*target = raw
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
