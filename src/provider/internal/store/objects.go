package store

// Objects 是按 key 存取字节的持久层：provider 自己的数据（配方声明、交付包、catalog）
// 都放这里，不再依赖档案目录。
//
//	file → 本地目录（开发、CI、单机）；key 就是相对根目录的路径
//	oss  → 对象存储（生产 FC）；key 就是对象键，与 job 记录同桶不同键
//
// key 形如 "catalog/registry.json"、"delivery/<包名>.zip"、"recipe/<slug>/contract.json"。
// 「读不到」与「空」区分开：Get 对不存在返回 (nil, nil)，其余错误一律上报。

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"

	"github.com/quanttide/qtcloud-data-provider/internal/config"
)

// Objects 是持久层的读写接口。
type Objects interface {
	// Get 取一个对象；不存在返回 (nil, nil)。
	Get(key string) ([]byte, error)
	// Put 写一个对象，覆盖已有。
	Put(key string, data []byte) error
	// List 列出前缀下的全部 key，升序。
	List(prefix string) ([]string, error)
	// Stat 取对象大小；不存在返回错误。
	Stat(key string) (int64, error)
	// Delete 删一个对象；不存在视为成功。
	Delete(key string) error
}

// ObjectsFromEnv 按配置建持久层：驱动与桶名沿用 STORE_DRIVER / STORE_PATH，
// file 驱动的根目录是本地数据根（QTCLOUD_DATA_ROOT 或 provider 目录下的 data/）。
func ObjectsFromEnv() (Objects, error) {
	cfg := config.Load()
	switch cfg.StoreDriver {
	case "", "file":
		return &fileObjects{root: cfg.DataDir()}, nil
	case "oss":
		bucket, err := newOSSBucket(cfg.StorePath)
		if err != nil {
			return nil, err
		}
		return &ossObjects{bucket: bucket}, nil
	default:
		return nil, fmt.Errorf("未知的 store 驱动：%s（可选 file / oss）", cfg.StoreDriver)
	}
}

// NewFileObjects 以 root 为根建本地持久层；测试与迁移工具用。
func NewFileObjects(root string) Objects {
	return &fileObjects{root: root}
}

// checkKey 挡住会逃出根目录的 key：绝对路径、..、反斜杠一律拒绝。
func checkKey(key string) error {
	if key == "" || strings.HasPrefix(key, "/") || strings.Contains(key, "..") || strings.Contains(key, `\`) {
		return fmt.Errorf("非法的对象 key: %q", key)
	}
	return nil
}

// fileObjects 把对象落在本地根目录下，写入走临时文件 + rename。
type fileObjects struct {
	root string
}

func (f *fileObjects) path(key string) (string, error) {
	if err := checkKey(key); err != nil {
		return "", err
	}
	return filepath.Join(f.root, filepath.FromSlash(key)), nil
}

func (f *fileObjects) Get(key string) ([]byte, error) {
	p, err := f.path(key)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return raw, nil
}

func (f *fileObjects) Put(key string, data []byte) error {
	p, err := f.path(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

func (f *fileObjects) List(prefix string) ([]string, error) {
	keys := []string{}
	err := filepath.WalkDir(f.root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(f.root, p)
		if err != nil {
			return err
		}
		key := filepath.ToSlash(rel)
		if strings.HasSuffix(key, ".tmp") {
			return nil
		}
		if strings.HasPrefix(key, prefix) {
			keys = append(keys, key)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(keys)
	return keys, nil
}

func (f *fileObjects) Stat(key string) (int64, error) {
	p, err := f.path(key)
	if err != nil {
		return 0, err
	}
	info, err := os.Stat(p)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

func (f *fileObjects) Delete(key string) error {
	p, err := f.path(key)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// ossObjects 把对象写进桶，key 即对象键。
type ossObjects struct {
	bucket *oss.Bucket
}

// newOSSBucket 打开 STORE_PATH 指定的桶；凭证缺省直接报错。
func newOSSBucket(bucketName string) (*oss.Bucket, error) {
	cfg := config.Load()
	if bucketName == "" {
		return nil, fmt.Errorf("oss 驱动缺桶名（QTCLOUD_DATA_STORE_PATH）")
	}
	if cfg.OSSAccessKeyID == "" || cfg.OSSAccessKeySecret == "" {
		return nil, fmt.Errorf("oss 驱动缺凭证（QTCLOUD_OSS_ACCESS_KEY_ID / QTCLOUD_OSS_ACCESS_KEY_SECRET）")
	}
	client, err := oss.New(cfg.OSSEndpoint, cfg.OSSAccessKeyID, cfg.OSSAccessKeySecret)
	if err != nil {
		return nil, fmt.Errorf("初始化 OSS 客户端失败: %w", err)
	}
	bucket, err := client.Bucket(bucketName)
	if err != nil {
		return nil, fmt.Errorf("打开 OSS 桶 %s 失败: %w", bucketName, err)
	}
	return bucket, nil
}

func (o *ossObjects) Get(key string) ([]byte, error) {
	if err := checkKey(key); err != nil {
		return nil, err
	}
	exists, err := o.bucket.IsObjectExist(key)
	if err != nil {
		return nil, fmt.Errorf("判断对象 %s 是否存在失败: %w", key, err)
	}
	if !exists {
		return nil, nil
	}
	body, err := o.bucket.GetObject(key)
	if err != nil {
		return nil, fmt.Errorf("读取对象 %s 失败: %w", key, err)
	}
	defer body.Close()
	return io.ReadAll(body)
}

func (o *ossObjects) Put(key string, data []byte) error {
	if err := checkKey(key); err != nil {
		return err
	}
	if err := o.bucket.PutObject(key, bytes.NewReader(data)); err != nil {
		return fmt.Errorf("写入对象 %s 失败: %w", key, err)
	}
	return nil
}

func (o *ossObjects) List(prefix string) ([]string, error) {
	keys := []string{}
	marker := ""
	for {
		result, err := o.bucket.ListObjects(oss.Prefix(prefix), oss.Marker(marker))
		if err != nil {
			return nil, fmt.Errorf("列出 %s 下的对象失败: %w", prefix, err)
		}
		for _, obj := range result.Objects {
			keys = append(keys, obj.Key)
		}
		if !result.IsTruncated {
			break
		}
		marker = result.NextMarker
	}
	sort.Strings(keys)
	return keys, nil
}

func (o *ossObjects) Stat(key string) (int64, error) {
	if err := checkKey(key); err != nil {
		return 0, err
	}
	meta, err := o.bucket.GetObjectDetailedMeta(key)
	if err != nil {
		return 0, fmt.Errorf("读取对象 %s 元数据失败: %w", key, err)
	}
	size := int64(0)
	if v := meta.Get("Content-Length"); v != "" {
		if _, err := fmt.Sscan(v, &size); err != nil {
			return 0, fmt.Errorf("对象 %s 的 Content-Length 读不懂: %w", key, err)
		}
	}
	return size, nil
}

func (o *ossObjects) Delete(key string) error {
	if err := checkKey(key); err != nil {
		return err
	}
	if err := o.bucket.DeleteObject(key); err != nil {
		return fmt.Errorf("删除对象 %s 失败: %w", key, err)
	}
	return nil
}

// SplitKey 把 "delivery/<slug>/manifest.json" 拆成 ("delivery/<slug>", "manifest.json")；
// 没有目录段时第二段为空。用于从 key 列表还原目录结构。
func SplitKey(key string) (dir, base string) {
	dir, base = path.Split(key)
	return strings.TrimSuffix(dir, "/"), base
}
