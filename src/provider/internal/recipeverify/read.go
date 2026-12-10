package recipeverify

// 读交付包：把持久层里的包读回来，供 Studio 展示与人工校验。
//
// 只读，不改包内任何东西。列表按 manifest 的时间倒序，包名即 catalog 里的 volume 名。

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/quanttide/qtcloud-data-provider/internal/store"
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

// BundleContent 是包内三份文件的原文。
type BundleContent struct {
	Name     string          `json:"name"`
	Recipe   json.RawMessage `json:"recipe"`
	Dataset  json.RawMessage `json:"dataset"`
	Manifest json.RawMessage `json:"manifest"`
}

// ListBundles 列出持久层里的交付包，按生成时间倒序返回；一个没有时返回空列表而不是报错。
func ListBundles(objs store.Objects) ([]BundleSummary, error) {
	keys, err := objs.List(deliveryPrefix)
	if err != nil {
		return nil, fmt.Errorf("列出交付包失败: %w", err)
	}

	// 分拣两种形态：<包名>.zip 是每轮留档，delivery/<slug>/<文件> 是定稿目录
	slugs := map[string]bool{}
	zips := []string{}
	for _, key := range keys {
		rel := strings.TrimPrefix(key, deliveryPrefix)
		if strings.HasSuffix(rel, ".zip") {
			zips = append(zips, strings.TrimSuffix(rel, ".zip"))
			continue
		}
		dir, base := store.SplitKey(rel)
		if dir != "" && base == bundleManifestFile {
			slugs[dir] = true
		}
	}
	sortedSlugs := make([]string, 0, len(slugs))
	for slug := range slugs {
		sortedSlugs = append(sortedSlugs, slug)
	}
	sort.Strings(sortedSlugs)

	volumes := loadRegistry(objs)
	summaries := make([]BundleSummary, 0, len(sortedSlugs)+len(zips))
	// 先收定稿目录：同一配方有定稿时，它的历轮 zip 只是留档，不进列表
	finalized := map[string]bool{}
	for _, slug := range sortedSlugs {
		summary, ok := summaryFromDir(objs, slug, volumes)
		if !ok {
			continue
		}
		summaries = append(summaries, summary)
		finalized[summary.Recipe] = true
	}
	for _, name := range zips {
		content, err := ReadBundle(objs, name)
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
			// 这条配方已有定稿，zip 只是历史留档
			continue
		}
		summary := BundleSummary{
			Name:        name,
			Recipe:      manifest.Recipe,
			GeneratedAt: manifest.GeneratedAt,
			Progress:    manifest.Progress,
			Count:       dataset.Count,
			Path:        deliveryPrefix + name + ".zip",
		}
		if size, err := objs.Stat(deliveryPrefix + name + ".zip"); err == nil {
			summary.Size = size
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

// summaryFromDir 把定稿目录读成一条摘要；目录里没 manifest 就不算。
func summaryFromDir(objs store.Objects, slug string, volumes map[string]Volume) (BundleSummary, bool) {
	content, err := ReadBundle(objs, slug)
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
		Path:        deliveryPrefix + slug,
	}
	if volume, ok := volumes[name]; ok {
		summary.ArtifactType = volume.ArtifactType
	}
	if summary.Recipe == "" {
		summary.Recipe = slug
	}
	if summary.ArtifactType == "" {
		// 定稿目录：判定全通过即交付，否则仍算预审
		summary.ArtifactType = ArtifactPreReview
		if isAllPassed(manifest.Judgments) {
			summary.ArtifactType = ArtifactFinalDelivery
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

// ReadBundle 读一个包的三份原文；定稿目录与 zip 都认。
func ReadBundle(objs store.Objects, name string) (BundleContent, error) {
	name = strings.TrimSuffix(name, ".zip")
	if name == "" || strings.ContainsAny(name, `/\`) {
		return BundleContent{}, fmt.Errorf("非法的包名: %q", name)
	}
	if content, err := readBundleDir(objs, name); err == nil {
		return content, nil
	}
	raw, err := objs.Get(deliveryPrefix + name + ".zip")
	if err != nil {
		return BundleContent{}, err
	}
	if raw == nil {
		return BundleContent{}, fmt.Errorf("打开交付包失败: %w", os.ErrNotExist)
	}
	reader, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return BundleContent{}, fmt.Errorf("打开交付包失败: %w", err)
	}

	content := BundleContent{Name: name}
	for _, file := range reader.File {
		opened, err := file.Open()
		if err != nil {
			return BundleContent{}, err
		}
		data, err := io.ReadAll(opened)
		opened.Close()
		if err != nil {
			return BundleContent{}, err
		}
		switch file.Name {
		case bundleContractFile:
			content.Recipe = data
		case bundleDatasetFile:
			content.Dataset = data
		case bundleManifestFile:
			content.Manifest = data
		}
	}
	if len(content.Dataset) == 0 || len(content.Manifest) == 0 {
		return BundleContent{}, fmt.Errorf("交付包 %s 缺 dataset 或 manifest", name)
	}
	return content, nil
}

// readBundleDir 读定稿目录（contract.json / dataset.json / manifest.json）。
func readBundleDir(objs store.Objects, slug string) (BundleContent, error) {
	content := BundleContent{Name: slug}
	pairs := map[string]*json.RawMessage{
		bundleContractFile: &content.Recipe,
		bundleDatasetFile:  &content.Dataset,
		bundleManifestFile: &content.Manifest,
	}
	for file, target := range pairs {
		raw, err := objs.Get(deliveryPrefix + slug + "/" + file)
		if err != nil {
			return BundleContent{}, err
		}
		if raw == nil {
			return BundleContent{}, fmt.Errorf("定稿目录缺 %s", file)
		}
		*target = raw
	}
	return content, nil
}
