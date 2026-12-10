package config

// 配置只走本包：默认值写在这里，环境变量逐项覆盖（顺序固定：默认值 → 环境变量）。
//
// 环境变量前缀 <应用>_ = QTCLOUD_DATA_；OSS 凭证沿用组织统一前缀 QTCLOUD_OSS_
// （与 qtcloud-course / qtcloud-crowd 的 OSS store 同名，便于一套密钥跨服务）。
//
// 持久化（store）用三段语义：STORE_DRIVER 选驱动，STORE_PATH 的含义随驱动变——
// file 是本地文件路径，oss 是桶名；STORE_KEY 只在 oss 驱动下有意义。

import (
	"os"
	"path/filepath"
	"strings"
)

const (
	appPrefix = "QTCLOUD_DATA_"
	ossPrefix = "QTCLOUD_OSS_"
)

// Config 是 provider 的全部可配项。
type Config struct {
	// 监听地址，形如 ":8080"
	Addr string

	// 持久化：文件（默认，本地与 CI 用）或对象存储（生产 FC 用）
	StoreDriver string
	StorePath   string
	StoreKey    string

	// 对象存储连接信息（仅 oss 驱动需要）
	OSSEndpoint        string
	OSSAccessKeyID     string
	OSSAccessKeySecret string

	// 数据根目录与各子目录
	DataRoot    string
	CatalogDir  string
	DeliveryDir string
	SpecDir     string

	// Pipeline 执行边界
	PipelinesDir      string
	PipelineScriptDir string
	PipelineInputDir  string
	PipelineWorkRoot  string
	PythonBin         string

	// 跨域放行名单（逗号分隔），缺省只放 lite 线上域名与本地开发端口
	AllowedOrigins string

	// Dropbox 传输凭证
	DropboxAccessToken string
}

// Load 读取配置：每项都给默认值，只有「不给就起不来」的项留空由使用处报错。
func Load() *Config {
	root := appEnv("ROOT", "")

	cfg := &Config{
		Addr:               appEnv("ADDR", ":8080"),
		StoreDriver:        strings.ToLower(appEnv("STORE_DRIVER", "file")),
		StorePath:          appEnv("STORE_PATH", ""),
		StoreKey:           appEnv("STORE_KEY", "provider-jobs.json"),
		OSSEndpoint:        ossEnv("ENDPOINT", "oss-cn-hangzhou.aliyuncs.com"),
		OSSAccessKeyID:     ossEnv("ACCESS_KEY_ID", ""),
		OSSAccessKeySecret: ossEnv("ACCESS_KEY_SECRET", ""),
		DataRoot:           root,
		PipelinesDir:       appEnv("PIPELINES_DIR", ""),
		PipelineScriptDir:  appEnv("PIPELINE_SCRIPT_DIR", ""),
		PipelineInputDir:   appEnv("PIPELINE_INPUT_DIR", ""),
		PipelineWorkRoot:   appEnv("PIPELINE_WORK_ROOT", ""),
		PythonBin:          appEnv("PYTHON_BIN", ""),
		AllowedOrigins:     appEnv("ALLOWED_ORIGINS", ""),
		DropboxAccessToken: appEnv("DROPBOX_ACCESS_TOKEN", ""),
	}

	cfg.CatalogDir = subDir(appEnv("CATALOG_DIR", ""), root, "catalog", ".quanttide/data/catalog")
	cfg.DeliveryDir = subDir(appEnv("DELIVERY_DIR", ""), root, "delivery", ".quanttide/data/delivery")
	// SpecDir 留空表示「按当前工作目录算」，由 internal/specstore 兜底
	cfg.SpecDir = subDir(appEnv("SPEC_DIR", ""), root, "spec", "")

	if cfg.PipelinesDir == "" {
		cfg.PipelinesDir = filepath.Join(cfg.fallbackDataDir(), "pipelines")
	}
	if cfg.StorePath == "" && cfg.StoreDriver == "file" {
		cfg.StorePath = filepath.Join(cfg.CatalogDir, "provider-jobs.json")
	}
	return cfg
}

// subDir 解析子目录：专项变量 > QTCLOUD_DATA_ROOT/<名> > fallback。
func subDir(value, root, name, fallback string) string {
	if v := strings.TrimSpace(value); v != "" {
		return v
	}
	if root != "" {
		return filepath.Join(root, name)
	}
	return fallback
}

// DataDir 是本地数据根：QTCLOUD_DATA_ROOT 优先，否则 provider 目录下的 data/。
// 运行数据不进 .quanttide/（那是元数据与契约的地盘），也不入库（.gitignore 过滤）。
func (c *Config) DataDir() string {
	if c.DataRoot != "" {
		return c.DataRoot
	}
	return "data"
}

func (c *Config) fallbackDataDir() string {
	if c.DataRoot != "" {
		return c.DataRoot
	}
	return filepath.Join(".quanttide", "data")
}

func appEnv(name, def string) string {
	if v := strings.TrimSpace(os.Getenv(appPrefix + name)); v != "" {
		return v
	}
	return def
}

func ossEnv(name, def string) string {
	if v := strings.TrimSpace(os.Getenv(ossPrefix + name)); v != "" {
		return v
	}
	return def
}
