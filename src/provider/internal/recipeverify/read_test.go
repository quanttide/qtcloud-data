package recipeverify

import (
	"encoding/json"
	"path/filepath"
	"testing"
	"time"
)

func TestListAndReadBundle(t *testing.T) {
	deliveryDir := t.TempDir()
	catalogDir := t.TempDir()
	now := time.Date(2026, 12, 9, 11, 30, 0, 0, time.UTC)
	result := healthyResult()

	bundle, err := Package(sampleContract(), result, JudgeAll([]string{"reachable", "no-body"}, result, ""), now, deliveryDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := RegisterVolume(catalogDir, VolumeOf(bundle, "market-management", "claim-1", now)); err != nil {
		t.Fatal(err)
	}

	list, err := ListBundles(deliveryDir, catalogDir)
	if err != nil {
		t.Fatalf("列表失败: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("应有一条交付包，实际 %d", len(list))
	}
	summary := list[0]
	if summary.Recipe != "market-management" || summary.Progress != "2/2" || summary.Count != 3 {
		t.Errorf("摘要字段不全: %+v", summary)
	}
	if summary.ArtifactType != ArtifactFinalDelivery {
		t.Errorf("要从 catalog 取 artifact_type，实际 %q", summary.ArtifactType)
	}

	content, err := ReadBundle(deliveryDir, bundle.Name)
	if err != nil {
		t.Fatalf("读包失败: %v", err)
	}
	var dataset Dataset
	if err := json.Unmarshal(content.Dataset, &dataset); err != nil {
		t.Fatalf("dataset 读不出: %v", err)
	}
	if len(dataset.Records) != 3 {
		t.Errorf("包里的数据要能读回来，实际 %d 条", len(dataset.Records))
	}
	var manifest Manifest
	if err := json.Unmarshal(content.Manifest, &manifest); err != nil {
		t.Fatalf("manifest 读不出: %v", err)
	}
	if len(manifest.Judgments) != 2 {
		t.Errorf("manifest 判定要能读回来，实际 %d 条", len(manifest.Judgments))
	}
}

func TestListBundlesEmptyDirIsNotError(t *testing.T) {
	list, err := ListBundles(filepath.Join(t.TempDir(), "missing"), t.TempDir())
	if err != nil {
		t.Fatalf("目录不存在不该报错: %v", err)
	}
	if len(list) != 0 {
		t.Errorf("应为空列表，实际 %d 条", len(list))
	}
}

func TestReadBundleRejectsPathTraversal(t *testing.T) {
	if _, err := ReadBundle(t.TempDir(), "../etc/passwd"); err == nil {
		t.Error("包名带路径分隔符要拒绝")
	}
}
