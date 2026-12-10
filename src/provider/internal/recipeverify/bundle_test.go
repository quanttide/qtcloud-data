package recipeverify

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-data-provider/internal/store"
)

func sampleContract() RecipeContract {
	return RecipeContract{
		Slug: "market-management",
		Name: "麦肯锡营销案例采集",
		Acceptance: []Criterion{
			{ID: "reachable", Standard: "能采到", Check: "重跑一次", Evidence: "两次请求状态"},
			{ID: "no-body", Standard: "不落正文", Check: "看字段集合", Evidence: "字段清单"},
		},
	}
}

func TestPackageWritesRecipeAndDataset(t *testing.T) {
	objs := store.NewFileObjects(t.TempDir())
	now := time.Date(2026, 12, 9, 10, 52, 0, 0, time.UTC)
	result := healthySeries()
	judgments := JudgeAll([]string{"reachable", "fields"}, result)

	bundle, err := Package(sampleContract(), result, judgments, now, objs)
	if err != nil {
		t.Fatalf("打包失败: %v", err)
	}
	if bundle.Name != "market-management-20261209T105200Z" {
		t.Errorf("包名要带配方与时间，实际 %s", bundle.Name)
	}

	raw, err := objs.Get(bundle.Path)
	if err != nil || len(raw) == 0 {
		t.Fatalf("交付包没落进持久层: %v", err)
	}
	reader, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("交付包不是合法 zip: %v", err)
	}
	names := make([]string, 0, 3)
	for _, file := range reader.File {
		names = append(names, file.Name)
	}
	if len(names) != 3 || names[0] != "contract.json" || names[1] != "dataset.json" || names[2] != "manifest.json" {
		t.Fatalf("包内应有 contract/dataset/manifest 三个文件，实际 %v", names)
	}

	dataset := readZipJSON[Dataset](t, reader, "dataset.json")
	if dataset.Count != 12 || len(dataset.Series) != 12 {
		t.Errorf("dataset 要带本次采到的 12 个序列点，实际 count=%d series=%d", dataset.Count, len(dataset.Series))
	}
	if dataset.Series[0].Source == "" || dataset.Series[0].Raw == "" {
		t.Error("dataset 序列点要带来源与原始值")
	}

	recipe := readZipJSON[struct {
		Recipe RecipeContract `json:"recipe"`
	}](t, reader, "contract.json")
	if len(recipe.Recipe.Acceptance) != 2 || recipe.Recipe.Acceptance[0].Standard != "能采到" {
		t.Error("contract.json 要带契约原文，对方要照着复核")
	}

	manifest := readZipJSON[Manifest](t, reader, "manifest.json")
	if len(manifest.Files) != 2 {
		t.Errorf("manifest 记录的校验和应覆盖 recipe 与 dataset 两个文件，实际 %d", len(manifest.Files))
	}
	if manifest.Progress != "2/2" {
		t.Errorf("manifest 要带判定进度，实际 %s", manifest.Progress)
	}
	for _, file := range manifest.Files {
		if len(file.SHA256) != 64 {
			t.Errorf("%s 的 sha256 不像 sha256: %q", file.Name, file.SHA256)
		}
	}
}

func TestBundleArtifactTypeFollowsVerdict(t *testing.T) {
	objs := store.NewFileObjects(t.TempDir())
	now := time.Date(2026, 12, 9, 10, 52, 0, 0, time.UTC)

	passing, err := Package(sampleContract(), healthySeries(), JudgeAll([]string{"reachable", "fields"}, healthySeries()), now, objs)
	if err != nil {
		t.Fatalf("打包失败: %v", err)
	}
	if passing.ArtifactType() != ArtifactFinalDelivery {
		t.Errorf("五条全通过算交付，实际 %s", passing.ArtifactType())
	}

	blocked := healthySeries()
	blocked.Series = nil
	blocked.Blocked = true
	blocked.BlockedWhy = "取数入口返回 403"
	failing, err := Package(sampleContract(), blocked, JudgeAll([]string{"reachable", "fields"}, blocked), now.Add(time.Hour), objs)
	if err != nil {
		t.Fatalf("打包失败: %v", err)
	}
	if failing.ArtifactType() != ArtifactPreReview {
		t.Errorf("没通过只能算预审，实际 %s", failing.ArtifactType())
	}
	if failing.Path == passing.Path {
		t.Error("两次打包不能互相覆盖")
	}
}

func TestRegisterVolumeKeepsExistingEntries(t *testing.T) {
	objs := store.NewFileObjects(t.TempDir())
	first := Volume{Name: "old", Path: "delivery/old.zip", Size: 1, ReceivedAt: "2026-12-01 00:00:00", Status: "received", ArtifactType: ArtifactPreReview}
	if err := RegisterVolume(objs, first); err != nil {
		t.Fatalf("首次登记失败: %v", err)
	}

	second := Volume{Name: "new", Path: "delivery/new.zip", Size: 2, ReceivedAt: "2026-12-09 10:52:00", Status: "received", ArtifactType: ArtifactFinalDelivery, Recipe: "market-management"}
	if err := RegisterVolume(objs, second); err != nil {
		t.Fatalf("再次登记失败: %v", err)
	}

	raw, err := objs.Get(registryKey)
	if err != nil {
		t.Fatalf("read registry: %v", err)
	}
	entries := map[string]Volume{}
	if err := json.Unmarshal(raw, &entries); err != nil {
		t.Fatalf("registry.json 应是 name → volume 的表: %v", err)
	}
	if len(entries) != 2 || entries["old"].Path != "delivery/old.zip" {
		t.Errorf("登记新卷不能冲掉旧卷，实际 %+v", entries)
	}
	if entries["new"].Recipe != "market-management" {
		t.Errorf("卷要认得出自己的配方，实际 %q", entries["new"].Recipe)
	}
}

func TestRegisterVolumeRefusesBrokenRegistry(t *testing.T) {
	objs := store.NewFileObjects(t.TempDir())
	if err := objs.Put(registryKey, []byte("{not json")); err != nil {
		t.Fatal(err)
	}
	err := RegisterVolume(objs, Volume{Name: "x", Status: "received", ArtifactType: ArtifactPreReview})
	if err == nil {
		t.Error("registry.json 读不懂时要报错，不能悄悄覆盖别人的台账")
	}
}

func readZipJSON[T any](t *testing.T, reader *zip.Reader, name string) T {
	t.Helper()
	var zero T
	for _, file := range reader.File {
		if file.Name != name {
			continue
		}
		opened, err := file.Open()
		if err != nil {
			t.Fatalf("打开 %s 失败: %v", name, err)
		}
		defer opened.Close()
		if err := json.NewDecoder(opened).Decode(&zero); err != nil {
			t.Fatalf("%s 不是合法 JSON: %v", name, err)
		}
		return zero
	}
	t.Fatalf("包里没有 %s", name)
	return zero
}
