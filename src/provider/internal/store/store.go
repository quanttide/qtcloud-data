package store

// job 记录的持久化。接口只留读写一组方法，落盘方式按驱动分发：
//
//	file → 本地 JSON 文件（开发、CI、单机）；路径就是文件路径
//	oss  → 对象存储里一个 JSON 对象（生产 FC）；路径是桶名，对象键单独给
//
// 对象存储会失联，「读不到」不能伪装成「0 条」：两个驱动的 read 都返回 error，
// 由调用方决定是否让进程起不来。

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"

	"github.com/quanttide/qtcloud-data-provider/internal/config"
)

type JobRecord struct {
	ID         string    `json:"id"`
	CustomerID string    `json:"customer_id"`
	Blueprint  string    `json:"blueprint,omitempty"`
	Pipeline   string    `json:"pipeline"`
	Status     string    `json:"status"` // running/success/failed
	Input      string    `json:"input,omitempty"`
	Output     string    `json:"output,omitempty"`
	Error      string    `json:"error,omitempty"`
	StartedAt  string    `json:"started_at,omitempty"`
	FinishedAt string    `json:"finished_at,omitempty"`
	Steps      []JobStep `json:"steps,omitempty"`
}

type JobStep struct {
	Name     string `json:"name"`
	Resource string `json:"resource,omitempty"`
	Input    string `json:"input,omitempty"`
	Output   string `json:"output,omitempty"`
	Status   string `json:"status"`
}

// Config 是持久化配置：Driver 选驱动，Path 的含义随驱动变。
type Config struct {
	Driver string // file / oss
	Path   string // file: 文件路径；oss: 桶名
	Key    string // oss: 对象键
}

// backend 是 job 记录的落盘方式。
type backend interface {
	read() ([]byte, error)
	write([]byte) error
}

type Store struct {
	mu      sync.RWMutex
	jobs    map[string]*JobRecord
	backend backend
}

// New 按驱动分发；Driver 为空时用 file。
func New(cfg Config) (*Store, error) {
	s := &Store{jobs: make(map[string]*JobRecord)}

	driver := cfg.Driver
	if driver == "" {
		driver = "file"
	}

	switch driver {
	case "file":
		s.backend = &fileBackend{path: cfg.Path}
	case "oss":
		b, err := newOSSBackend(cfg.Path, cfg.Key)
		if err != nil {
			return nil, err
		}
		s.backend = b
	default:
		return nil, fmt.Errorf("未知的 store 驱动：%s（可选 file / oss）", driver)
	}

	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

// NewFromEnv 按配置项建 store；驱动与路径都来自 QTCLOUD_DATA_STORE_*。
func NewFromEnv() (*Store, error) {
	cfg := config.Load()
	return New(Config{Driver: cfg.StoreDriver, Path: cfg.StorePath, Key: cfg.StoreKey})
}

func (s *Store) SaveJob(r *JobRecord) error {
	if r == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs[r.ID] = cloneJob(r)
	return s.persistLocked()
}

func (s *Store) GetJob(id string) *JobRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneJob(s.jobs[id])
}

func (s *Store) ListJobs() []*JobRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*JobRecord, 0, len(s.jobs))
	for _, r := range s.jobs {
		out = append(out, cloneJob(r))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].StartedAt == out[j].StartedAt {
			return out[i].ID < out[j].ID
		}
		return out[i].StartedAt > out[j].StartedAt
	})
	return out
}

func (s *Store) load() error {
	if s.backend == nil {
		return nil
	}
	raw, err := s.backend.read()
	if err != nil {
		return err
	}
	if len(raw) == 0 {
		return nil
	}

	jobs := make(map[string]*JobRecord)
	if err := json.Unmarshal(raw, &jobs); err != nil {
		return err
	}
	for id, job := range jobs {
		if job == nil {
			continue
		}
		if job.ID == "" {
			job.ID = id
		}
		s.jobs[job.ID] = cloneJob(job)
	}
	return nil
}

func (s *Store) persistLocked() error {
	if s.backend == nil {
		return nil
	}
	raw, err := json.MarshalIndent(s.jobs, "", "  ")
	if err != nil {
		return err
	}
	return s.backend.write(raw)
}

// fileBackend 把全部 job 记录写成一个本地 JSON 文件。
type fileBackend struct {
	path string
}

func (b *fileBackend) read() ([]byte, error) {
	if b.path == "" {
		return nil, nil
	}
	raw, err := os.ReadFile(b.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return raw, nil
}

func (b *fileBackend) write(raw []byte) error {
	if b.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(b.path), 0o700); err != nil {
		return err
	}
	tmp := b.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, b.path)
}

// ossBackend 把全部 job 记录写成一个对象；对象不存在视为空，其余错误一律上报。
type ossBackend struct {
	bucket *oss.Bucket
	key    string
}

func newOSSBackend(bucketName, key string) (*ossBackend, error) {
	cfg := config.Load()
	if bucketName == "" {
		return nil, fmt.Errorf("oss 驱动缺桶名（QTCLOUD_DATA_STORE_PATH）")
	}
	if cfg.OSSAccessKeyID == "" || cfg.OSSAccessKeySecret == "" {
		return nil, fmt.Errorf("oss 驱动缺凭证（QTCLOUD_OSS_ACCESS_KEY_ID / QTCLOUD_OSS_ACCESS_KEY_SECRET）")
	}
	if key == "" {
		key = "provider-jobs.json"
	}
	client, err := oss.New(cfg.OSSEndpoint, cfg.OSSAccessKeyID, cfg.OSSAccessKeySecret)
	if err != nil {
		return nil, fmt.Errorf("初始化 OSS 客户端失败: %w", err)
	}
	bucket, err := client.Bucket(bucketName)
	if err != nil {
		return nil, fmt.Errorf("打开 OSS 桶 %s 失败: %w", bucketName, err)
	}
	return &ossBackend{bucket: bucket, key: key}, nil
}

func (b *ossBackend) read() ([]byte, error) {
	exists, err := b.bucket.IsObjectExist(b.key)
	if err != nil {
		return nil, fmt.Errorf("判断对象 %s 是否存在失败: %w", b.key, err)
	}
	if !exists {
		return nil, nil
	}
	body, err := b.bucket.GetObject(b.key)
	if err != nil {
		return nil, fmt.Errorf("读取对象 %s 失败: %w", b.key, err)
	}
	defer body.Close()

	return io.ReadAll(body)
}

func (b *ossBackend) write(raw []byte) error {
	if err := b.bucket.PutObject(b.key, bytes.NewReader(raw)); err != nil {
		return fmt.Errorf("写入对象 %s 失败: %w", b.key, err)
	}
	return nil
}

func cloneJob(job *JobRecord) *JobRecord {
	if job == nil {
		return nil
	}
	out := *job
	if job.Steps != nil {
		out.Steps = append([]JobStep(nil), job.Steps...)
	}
	return &out
}
