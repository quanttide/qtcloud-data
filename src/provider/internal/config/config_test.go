package config

// 配置前缀与默认值：环境变量只认 QTCLOUD_DATA_*，OSS 凭证走 QTCLOUD_OSS_*。

import (
	"path/filepath"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	for _, name := range []string{
		"QTCLOUD_DATA_ADDR", "QTCLOUD_DATA_STORE_DRIVER", "QTCLOUD_DATA_STORE_PATH",
		"QTCLOUD_DATA_STORE_KEY", "QTCLOUD_DATA_ROOT", "QTCLOUD_DATA_PROFILE_DIR",
		"QTCLOUD_DATA_CATALOG_DIR", "QTCLOUD_DATA_DELIVERY_DIR", "QTCLOUD_DATA_SPEC_DIR",
	} {
		t.Setenv(name, "")
	}

	cfg := Load()
	if cfg.Addr != ":8080" {
		t.Fatalf("Addr = %q", cfg.Addr)
	}
	if cfg.StoreDriver != "file" {
		t.Fatalf("StoreDriver = %q", cfg.StoreDriver)
	}
	if want := filepath.Join(".quanttide", "data", "catalog", "provider-jobs.json"); cfg.StorePath != want {
		t.Fatalf("StorePath = %q, want %q", cfg.StorePath, want)
	}
	if cfg.StoreKey != "provider-jobs.json" {
		t.Fatalf("StoreKey = %q", cfg.StoreKey)
	}
	if want := filepath.Join("data", "profile"); cfg.ProfileDir != want {
		t.Fatalf("ProfileDir = %q, want %q", cfg.ProfileDir, want)
	}
	if cfg.SpecDir != "" {
		t.Fatalf("SpecDir 该留空交给 specstore 兜底，实际 %q", cfg.SpecDir)
	}
}

func TestLoadOverridesByAppPrefix(t *testing.T) {
	t.Setenv("QTCLOUD_DATA_ADDR", ":9000")
	t.Setenv("QTCLOUD_DATA_STORE_DRIVER", "OSS")
	t.Setenv("QTCLOUD_DATA_STORE_PATH", "qtcloud-data-provider")
	t.Setenv("QTCLOUD_DATA_PROFILE_DIR", "/app/profile")
	t.Setenv("QTCLOUD_DATA_PYTHON_BIN", "python3.12")

	// 旧名字不再生效：改了前缀就要真按前缀读
	t.Setenv("PROFILE_DIR", "/should-be-ignored")

	cfg := Load()
	if cfg.Addr != ":9000" {
		t.Fatalf("Addr = %q", cfg.Addr)
	}
	if cfg.StoreDriver != "oss" {
		t.Fatalf("StoreDriver 该统一小写，实际 %q", cfg.StoreDriver)
	}
	if cfg.StorePath != "qtcloud-data-provider" {
		t.Fatalf("StorePath = %q", cfg.StorePath)
	}
	if cfg.ProfileDir != "/app/profile" {
		t.Fatalf("ProfileDir = %q", cfg.ProfileDir)
	}
	if cfg.PythonBin != "python3.12" {
		t.Fatalf("PythonBin = %q", cfg.PythonBin)
	}
}

func TestLoadRootExpandsSubDirs(t *testing.T) {
	t.Setenv("QTCLOUD_DATA_ROOT", "/data")
	t.Setenv("QTCLOUD_DATA_PROFILE_DIR", "")
	t.Setenv("QTCLOUD_DATA_CATALOG_DIR", "")
	t.Setenv("QTCLOUD_DATA_DELIVERY_DIR", "")
	t.Setenv("QTCLOUD_DATA_SPEC_DIR", "")

	cfg := Load()
	if cfg.ProfileDir != "/data/profile" || cfg.CatalogDir != "/data/catalog" || cfg.DeliveryDir != "/data/delivery" {
		t.Fatalf("ROOT 下的子目录不对: %+v", cfg)
	}
	if cfg.SpecDir != "/data/spec" {
		t.Fatalf("SpecDir = %q", cfg.SpecDir)
	}
}

func TestLoadOSSDefaults(t *testing.T) {
	t.Setenv("QTCLOUD_OSS_ENDPOINT", "")
	cfg := Load()
	if cfg.OSSEndpoint != "oss-cn-hangzhou.aliyuncs.com" {
		t.Fatalf("OSSEndpoint = %q", cfg.OSSEndpoint)
	}
}
