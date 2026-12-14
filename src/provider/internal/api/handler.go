package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-data-provider/internal/config"
	"github.com/quanttide/qtcloud-data-provider/internal/pipeline"
	"github.com/quanttide/qtcloud-data-provider/internal/provider"
	"github.com/quanttide/qtcloud-data-provider/internal/recipeverify"
	"github.com/quanttide/qtcloud-data-provider/internal/specstore"
	"github.com/quanttide/qtcloud-data-provider/internal/store"
)

type Handler struct {
	Store   *store.Store
	Objects store.Objects
}

func NewHandler(s *store.Store, objs store.Objects) *Handler {
	return &Handler{Store: s, Objects: objs}
}

// GET /providers — 列出支持的提供商
func (h *Handler) ListProviders(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(provider.List())
}

// GET /blueprints — 从 CLI 生成的 Specification YAML 目录列出蓝图
func (h *Handler) ListBlueprints(w http.ResponseWriter, r *http.Request) {
	summaries, err := specstore.LoadBlueprintSummaries(specstore.SpecDir())
	if err != nil {
		log.Printf("load blueprints failed: %v", err)
		http.Error(w, "failed to load blueprints", http.StatusInternalServerError)
		return
	}
	writeJSON(w, summaries)
}

// GET /blueprints/{name} — 查看单个蓝图详情
func (h *Handler) GetBlueprint(w http.ResponseWriter, r *http.Request) {
	blueprint, err := specstore.LoadBlueprintByName(specstore.SpecDir(), r.PathValue("name"))
	if err != nil {
		if errors.Is(err, specstore.ErrNotFound) {
			http.Error(w, "blueprint not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, specstore.ErrInvalidName) {
			http.Error(w, "invalid blueprint name", http.StatusBadRequest)
			return
		}
		log.Printf("load blueprint failed: %v", err)
		http.Error(w, "failed to load blueprint", http.StatusInternalServerError)
		return
	}
	writeJSON(w, blueprint)
}

// POST /blueprints/{name}/runs — 执行 Blueprint Pipeline
func (h *Handler) RunBlueprint(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CustomerID string `json:"customer_id"`
		InputPath  string `json:"input_path"`
		WorkDir    string `json:"work_dir"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	body.CustomerID = strings.TrimSpace(body.CustomerID)
	body.InputPath = strings.TrimSpace(body.InputPath)
	body.WorkDir = strings.TrimSpace(body.WorkDir)
	if body.CustomerID == "" || body.InputPath == "" {
		http.Error(w, "customer_id and input_path are required", http.StatusBadRequest)
		return
	}
	if err := validatePathUnderOptionalRoot(body.InputPath, "QTCLOUD_DATA_PIPELINE_INPUT_DIR"); err != nil {
		http.Error(w, "input_path is outside allowed root", http.StatusBadRequest)
		return
	}

	blueprint, err := specstore.LoadBlueprintByName(specstore.SpecDir(), r.PathValue("name"))
	if err != nil {
		if errors.Is(err, specstore.ErrNotFound) {
			http.Error(w, "blueprint not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, specstore.ErrInvalidName) {
			http.Error(w, "invalid blueprint name", http.StatusBadRequest)
			return
		}
		log.Printf("load blueprint for run failed: %v", err)
		http.Error(w, "failed to load blueprint", http.StatusInternalServerError)
		return
	}

	startedAt := time.Now().UTC()
	job := &store.JobRecord{
		ID:         newJobID(body.CustomerID, startedAt),
		CustomerID: body.CustomerID,
		Blueprint:  blueprint.Name,
		Pipeline:   blueprint.Pipeline.Name,
		Status:     "running",
		Input:      body.InputPath,
		StartedAt:  startedAt.Format(time.RFC3339),
	}
	if body.WorkDir == "" {
		workRoot := strings.TrimSpace(config.Load().PipelineWorkRoot)
		if workRoot == "" {
			workRoot = filepath.Join(os.TempDir(), "qtcloud-provider")
		}
		body.WorkDir = filepath.Join(workRoot, job.ID)
	}
	if err := validateWorkDirUnderOptionalRoot(body.WorkDir); err != nil {
		http.Error(w, "work_dir is outside allowed root", http.StatusBadRequest)
		return
	}
	if err := h.Store.SaveJob(job); err != nil {
		log.Printf("save running job failed: %v", err)
		http.Error(w, "failed to save job", http.StatusInternalServerError)
		return
	}

	result, err := pipeline.ExecuteBlueprint(r.Context(), *blueprint, body.InputPath, body.WorkDir)
	job.FinishedAt = time.Now().UTC().Format(time.RFC3339)
	if err != nil {
		job.Status = "failed"
		job.Error = safePipelineRunError(err)
		applyExecutionResult(job, result)
		if saveErr := h.Store.SaveJob(job); saveErr != nil {
			log.Printf("save failed job failed: %v", saveErr)
		}
		if errors.Is(err, pipeline.ErrInvalidDefinition) || errors.Is(err, pipeline.ErrNoExecutableResource) {
			log.Printf("blueprint pipeline is not executable: %v", err)
			http.Error(w, "blueprint pipeline is not executable", http.StatusUnprocessableEntity)
			return
		}
		log.Printf("pipeline execution failed: %v", err)
		http.Error(w, "pipeline execution failed", http.StatusInternalServerError)
		return
	}

	job.Status = "success"
	applyExecutionResult(job, result)
	if err := h.Store.SaveJob(job); err != nil {
		log.Printf("save completed job failed: %v", err)
		http.Error(w, "failed to save job", http.StatusInternalServerError)
		return
	}

	writeJSONStatus(w, http.StatusCreated, job)
}

// POST /transfer/send — 发送文件
func (h *Handler) TransferSend(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Provider   string `json:"provider"`
		LocalPath  string `json:"local_path"`
		RemotePath string `json:"remote_path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid request", 400)
		return
	}
	p, ok := provider.Get(body.Provider)
	if !ok {
		http.Error(w, "unknown provider: "+body.Provider, 400)
		return
	}
	link, err := p.Send(r.Context(), body.LocalPath, body.RemotePath)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"url": link})
}

// POST /transfer/receive — 接收文件
func (h *Handler) TransferReceive(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Provider  string `json:"provider"`
		URL       string `json:"url"`
		LocalPath string `json:"local_path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid request", 400)
		return
	}
	p, ok := provider.Get(body.Provider)
	if !ok {
		http.Error(w, "unknown provider", 400)
		return
	}
	if err := p.Receive(r.Context(), body.URL, body.LocalPath); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(200)
}

// GET /healthz — 存活检查（免鉴权）
func (h *Handler) Healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// GET /version — 版本信息
func (h *Handler) Version(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]string{
		"service": "qtcloud-provider",
		"version": provider.Version,
	})
}

// GET /process/jobs — 查看 process 执行记录
func (h *Handler) ListProcessJobs(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(h.Store.ListJobs())
}

// GET /recipe-bundles — 交付包列表：Studio 与人工校验读它
func (h *Handler) ListRecipeBundles(w http.ResponseWriter, r *http.Request) {
	bundles, err := recipeverify.ListBundles(h.Objects)
	if err != nil {
		log.Printf("读取交付包失败: %v", err)
		http.Error(w, "failed to list recipe bundles", http.StatusInternalServerError)
		return
	}
	writeJSON(w, bundles)
}

// GET /recipes — 从持久层列出配方（契约 + 蓝图 + 交付包条数）
//
// 数据云不内置配方内容，这条接口读的是持久层里的配方目录。
func (h *Handler) ListRecipes(w http.ResponseWriter, r *http.Request) {
	recipes, err := recipeverify.ListRecipes(h.Objects)
	if err != nil {
		log.Printf("读取配方清单失败: %v", err)
		http.Error(w, "failed to list recipes", http.StatusInternalServerError)
		return
	}
	writeJSON(w, recipes)
}

// GET /recipe-bundles/{name} — 包内三份原文：契约、数据、判定
func (h *Handler) GetRecipeBundle(w http.ResponseWriter, r *http.Request) {
	content, err := recipeverify.ReadBundle(h.Objects, r.PathValue("name"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			http.Error(w, "bundle not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, content)
}

// GET /process/jobs/{id} — 查看单个 process 执行记录
func (h *Handler) GetProcessJob(w http.ResponseWriter, r *http.Request) {
	job := h.Store.GetJob(r.PathValue("id"))
	if job == nil {
		http.Error(w, "job not found", http.StatusNotFound)
		return
	}
	writeJSON(w, job)
}

func writeJSON(w http.ResponseWriter, v any) {
	writeJSONStatus(w, http.StatusOK, v)
}

func writeJSONStatus(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func newJobID(customerID string, now time.Time) string {
	return sanitizeID(customerID) + "-" + strconv.FormatInt(now.UnixNano(), 10)
}

func sanitizeID(value string) string {
	var b strings.Builder
	for _, ch := range value {
		if ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '-' || ch == '_' {
			b.WriteRune(ch)
			continue
		}
		b.WriteByte('-')
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "job"
	}
	return out
}

func safePipelineRunError(err error) string {
	if errors.Is(err, pipeline.ErrInvalidDefinition) || errors.Is(err, pipeline.ErrNoExecutableResource) {
		return "blueprint pipeline is not executable"
	}
	return "pipeline execution failed"
}

func applyExecutionResult(job *store.JobRecord, result pipeline.ExecutionResult) {
	if result.Output != "" {
		job.Output = result.Output
	}
	job.Steps = make([]store.JobStep, 0, len(result.Steps))
	for _, step := range result.Steps {
		job.Steps = append(job.Steps, store.JobStep{
			Name:     step.Name,
			Resource: step.Resource,
			Input:    step.Input,
			Output:   step.Output,
			Status:   step.Status,
		})
	}
}

func validatePathUnderOptionalRoot(pathValue string, rootEnv string) error {
	root := strings.TrimSpace(pipelineRootField(rootEnv))
	if root == "" {
		return nil
	}
	_, err := pipeline.ResolvePathUnderRoot(root, pathValue, false)
	return err
}

// pipelineRootField 按环境变量名取对应的执行边界根目录（名字保持不变，便于对照文档）。
func pipelineRootField(name string) string {
	cfg := config.Load()
	if name == "QTCLOUD_DATA_PIPELINE_INPUT_DIR" {
		return cfg.PipelineInputDir
	}
	return ""
}

func validateWorkDirUnderOptionalRoot(pathValue string) error {
	root := strings.TrimSpace(config.Load().PipelineWorkRoot)
	if root == "" {
		return nil
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return err
	}
	_, err := pipeline.ResolvePathUnderRoot(root, pathValue, false)
	return err
}
