package recipeverify

// 与 qtdata provider 的往来：取契约、找认领、写结论。
//
// 契约与验收标准 id 全部取自接口（GET /content），验证方不在代码里存一份标准文字。
// 写结论只认机器令牌：人身份写会 401，结论必须来自跑过一遍的验证方。

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Criterion 是契约里的一条验收标准。
type Criterion struct {
	ID       string `json:"id"`
	Standard string `json:"standard"`
	Check    string `json:"check"`
	Evidence string `json:"evidence"`
}

// RecipeContract 是契约快照：判定只用 slug 与 acceptance，
// 其余字段（类别、摘要、来源、输入输出）随快照一起读写，打包时不丢内容。
type RecipeContract struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
	// Contract 是契约名，蓝图按它引用；缺省时各端按 slug 兜底
	Contract    string          `json:"contract,omitempty"`
	BelongsTo   string          `json:"belongsTo,omitempty"`
	Status      string          `json:"status,omitempty"`
	Summary     string          `json:"summary,omitempty"`
	Source      string          `json:"source,omitempty"`
	SourceLabel string          `json:"sourceLabel,omitempty"`
	Acceptance  []Criterion     `json:"acceptance"`
	Input       []ContractField `json:"input,omitempty"`
	Output      []ContractField `json:"output,omitempty"`
}

// ContractField 是契约里的一个字段说明。
type ContractField struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	Doc        string `json:"doc,omitempty"`
	Constraint string `json:"constraint,omitempty"`
	Guarantee  string `json:"guarantee,omitempty"`
}

// Criteria 返回标准 id，顺序即契约顺序。
func (r RecipeContract) Criteria() []string {
	ids := make([]string, 0, len(r.Acceptance))
	for _, criterion := range r.Acceptance {
		ids = append(ids, criterion.ID)
	}
	return ids
}

type contentResponse struct {
	Version int              `json:"version"`
	Recipes []RecipeContract `json:"recipes"`
}

// Claim 是一条认领记录。
type Claim struct {
	ID      string `json:"id"`
	Recipe  string `json:"recipe"`
	Org     string `json:"org,omitempty"`
	Claimed string `json:"claimed_by,omitempty"`
}

type claimRow struct {
	Claim    Claim  `json:"claim"`
	Verified bool   `json:"verified"`
	Progress string `json:"progress"`
}

type claimListResponse struct {
	Claims []claimRow `json:"claims"`
}

// AcceptanceMark 是一条要写回的结论。
type AcceptanceMark struct {
	Criterion string `json:"criterion"`
	Passed    bool   `json:"passed"`
	Verifier  string `json:"verifier"`
	Evidence  string `json:"evidence"`
}

// Client 访问 qtdata provider。
type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

// NewClient 默认 30 秒超时。
func NewClient(baseURL, token string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Token:   token,
		HTTP:    &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("编码请求体失败: %w", err)
		}
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, reader)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("%s %s 请求失败: %w", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%s %s → %d %s", method, path, resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("%s %s 返回不是预期 JSON: %w", method, path, err)
	}
	return nil
}

// Contract 取配方契约；未上架返回错误。
func (c *Client) Contract(ctx context.Context, slug string) (RecipeContract, error) {
	var content contentResponse
	if err := c.do(ctx, http.MethodGet, "/content", nil, &content); err != nil {
		return RecipeContract{}, err
	}
	for _, recipe := range content.Recipes {
		if recipe.Slug == slug {
			return recipe, nil
		}
	}
	return RecipeContract{}, fmt.Errorf("契约里没有配方 %s：未上架不验", slug)
}

// PendingClaims 取该配方尚未验证通过的认领，认领是别人的动作，这里只读。
func (c *Client) PendingClaims(ctx context.Context, slug string) ([]Claim, error) {
	var list claimListResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/qtdata/recipe-claims/all", nil, &list); err != nil {
		return nil, err
	}
	pending := make([]Claim, 0, len(list.Claims))
	for _, row := range list.Claims {
		if row.Claim.Recipe == slug && !row.Verified {
			pending = append(pending, row.Claim)
		}
	}
	return pending, nil
}

// PutAcceptance 写回一条结论；evidence 必填，空着服务端会 400。
func (c *Client) PutAcceptance(ctx context.Context, claimID string, mark AcceptanceMark) error {
	if strings.TrimSpace(mark.Evidence) == "" {
		return fmt.Errorf("criterion %s 缺证据：没留证的判定等于没判", mark.Criterion)
	}
	path := fmt.Sprintf("/api/v1/qtdata/recipe-claims/%s/acceptance", claimID)
	return c.do(ctx, http.MethodPut, path, mark, nil)
}
