package recipeverify

// 打包：一次验证的产出打成一个交付包——Recipe 与 Dataset 成对。
//
// 交付单元就是这两样：一条配方（含契约原文，对方可照着复跑）加本次采到的数据。
// 包里三个文件：contract.json（契约快照）、dataset.json（案例记录）、manifest.json（校验和与判定结论）。
// 打包与通过与否无关：没通过的也要留下来，才能看差在哪；能不能交付由 catalog 的 artifact_type 标。

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// 交付包内固定三个文件名。
const (
	bundleContractFile = "contract.json"
	bundleDatasetFile  = "dataset.json"
	bundleManifestFile = "manifest.json"
)

// artifact_type 取值，与 catalog 的 registry.json 口径一致。
const (
	ArtifactFinalDelivery = "final_delivery"
	ArtifactPreReview     = "pre_review"
)

// Dataset 是包里那份数据：一次采集的产出与它的口径（关键词、时间）。
//
// 两种产出分开装：网页抓取型配方给 records，接口取数型配方给 series（时间序列点）。
// 两处都留原文与来源，人工校验时按行对得上来源页。
type Dataset struct {
	Recipe      string        `json:"recipe"`
	CollectedAt string        `json:"collected_at"`
	Keywords    []string      `json:"keywords"`
	Count       int           `json:"count"`
	Records     []Record      `json:"records"`
	Series      []SeriesPoint `json:"series"`
}

// BundleFile 是包里一个文件的校验记录。
type BundleFile struct {
	Name   string `json:"name"`
	Bytes  int    `json:"bytes"`
	SHA256 string `json:"sha256"`
}

// Manifest 是包的目录：谁、什么时候、几条、判了什么。
type Manifest struct {
	Bundle      string       `json:"bundle"`
	Recipe      string       `json:"recipe"`
	GeneratedAt string       `json:"generated_at"`
	Progress    string       `json:"progress"`
	Files       []BundleFile `json:"files"`
	Judgments   []Judgment   `json:"judgments"`
}

// Bundle 是一次打包的结果。
type Bundle struct {
	Name      string
	Path      string
	Size      int64
	SHA256    string
	Manifest  Manifest
	AllPassed bool
}

// DeliveryDir 解析交付包目录：DELIVERY_DIR > DATA_ROOT/delivery > .quanttide/data/delivery。
func DeliveryDir() string {
	if dir := os.Getenv("DELIVERY_DIR"); dir != "" {
		return dir
	}
	if root := os.Getenv("DATA_ROOT"); root != "" {
		return filepath.Join(root, "delivery")
	}
	return filepath.Join(".quanttide", "data", "delivery")
}

// Package 把契约快照与这次采到的数据打成 zip；now 可注入，便于测试。
func Package(recipe RecipeContract, result Result, judgments []Judgment, now time.Time, outDir string) (Bundle, error) {
	stamp := now.UTC().Format("20060102T150405Z")
	bundleName := fmt.Sprintf("%s-%s", recipe.Slug, stamp)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return Bundle{}, fmt.Errorf("创建交付目录失败: %w", err)
	}
	path := filepath.Join(outDir, bundleName+".zip")

	records := result.Records
	if records == nil {
		// 被挡或零命中时给空数组，不落 null：下游按条遍历不用先判空
		records = []Record{}
	}
	series := result.Series
	if series == nil {
		series = []SeriesPoint{}
	}
	dataset := Dataset{
		Recipe:      recipe.Slug,
		CollectedAt: now.UTC().Format(time.RFC3339),
		Keywords:    result.Keywords,
		Count:       len(records) + len(series),
		Records:     records,
		Series:      series,
	}
	recipeJSON, err := json.MarshalIndent(map[string]any{"recipe": recipe}, "", "  ")
	if err != nil {
		return Bundle{}, err
	}
	datasetJSON, err := json.MarshalIndent(dataset, "", "  ")
	if err != nil {
		return Bundle{}, err
	}

	passed := 0
	for _, judgment := range judgments {
		if judgment.Passed {
			passed++
		}
	}
	allPassed := passed == len(judgments) && len(judgments) > 0

	manifest := Manifest{
		Bundle:      bundleName,
		Recipe:      recipe.Slug,
		GeneratedAt: now.UTC().Format(time.RFC3339),
		Progress:    fmt.Sprintf("%d/%d", passed, len(judgments)),
		Files: []BundleFile{
			checksum(bundleContractFile, recipeJSON),
			checksum(bundleDatasetFile, datasetJSON),
		},
		Judgments: judgments,
	}
	manifestJSON, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return Bundle{}, err
	}

	files := map[string][]byte{
		bundleContractFile: recipeJSON,
		bundleDatasetFile:  datasetJSON,
		bundleManifestFile: manifestJSON,
	}
	if err := writeZip(path, files); err != nil {
		return Bundle{}, err
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return Bundle{}, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return Bundle{}, err
	}
	// 同时把三份原文落到 <outDir>/<slug>/ ：档案仓按配方 slug 收定稿，那边存的就是这份数据，
	// 不另存一套。zip 留着做每轮的留档，目录只保留最近一次。
	if err := writeBundleDir(filepath.Join(outDir, recipe.Slug), files); err != nil {
		return Bundle{}, err
	}
	sum := sha256.Sum256(raw)
	return Bundle{
		Name:      bundleName,
		Path:      path,
		Size:      info.Size(),
		SHA256:    hex.EncodeToString(sum[:]),
		Manifest:  manifest,
		AllPassed: allPassed,
	}, nil
}

func checksum(name string, raw []byte) BundleFile {
	sum := sha256.Sum256(raw)
	return BundleFile{Name: name, Bytes: len(raw), SHA256: hex.EncodeToString(sum[:])}
}

// writeBundleDir 把包内三份原文写到 <dir>，覆盖上一轮：目录装定稿，zip 装历史。
func writeBundleDir(dir string, files map[string][]byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("创建配方目录失败: %w", err)
	}
	for _, name := range []string{bundleContractFile, bundleDatasetFile, bundleManifestFile} {
		if err := os.WriteFile(filepath.Join(dir, name), files[name], 0o644); err != nil {
			return fmt.Errorf("写入 %s 失败: %w", name, err)
		}
	}
	return nil
}

func writeZip(path string, files map[string][]byte) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("创建交付包失败: %w", err)
	}
	defer file.Close()

	writer := zip.NewWriter(file)
	// 固定写入顺序：recipe → dataset → manifest，便于比对校验和
	for _, name := range []string{bundleContractFile, bundleDatasetFile, bundleManifestFile} {
		entry, err := writer.Create(name)
		if err != nil {
			return err
		}
		if _, err := entry.Write(files[name]); err != nil {
			return err
		}
	}
	return writer.Close()
}

// ArtifactType 决定这个包在 catalog 里算什么：五条全通过才算交付，否则还停在预审。
func (b Bundle) ArtifactType() string {
	if b.AllPassed {
		return ArtifactFinalDelivery
	}
	return ArtifactPreReview
}
