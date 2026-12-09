// Package gateway 把长期令牌（PAT）换成本服务内的身份：每请求调 qtcloud-auth
// /userinfo 校验，通过后把 sub 注入请求上下文供工具回调使用。
//
// 口径（与连接器 README / SKILL.md 一致）：
//   - 每请求都校验，不缓存——撤销即时生效；
//   - 401 分三种错误码，提示不能合并：invalid_token（不存在/格式不对）、
//     token_revoked（已撤销）、token_expired（已过期）；
//   - 身份云不可用回 502，不自行放行；
//   - 403（令牌有效但无权代表某客户）不在这层，由工具回调按授权表回。
package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

type ctxKey struct{}

// Identity 是通过校验的调用者：sub 是操作人（账号 ID，改不了）。
type Identity struct {
	Sub  string
	Role string
}

// FromContext 取中间件注入的身份。
func FromContext(ctx context.Context) (Identity, bool) {
	id, ok := ctx.Value(ctxKey{}).(Identity)
	return id, ok
}

// Middleware 校验 Bearer 令牌并注入身份。users 每请求调一次 /userinfo。
func Middleware(users *identity.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, err := users.UserInfo(r.Context(), r.Header.Get("Authorization"))
			if err != nil {
				writeAuthError(w, err)
				return
			}
			ctx := context.WithValue(r.Context(), ctxKey{}, Identity{Sub: user.Sub, Role: user.Role})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// writeAuthError 按三种鉴权结论给不同错误码（对外契约，别合并）。
func writeAuthError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch {
	case errors.Is(err, identity.ErrTokenRevoked):
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "token_revoked", "error_description": "令牌已撤销，请重新创建",
		})
	case errors.Is(err, identity.ErrTokenExpired):
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "token_expired", "error_description": "令牌已过期，请重新创建",
		})
	case errors.Is(err, identity.ErrUnauthorized):
		// 含「没带 Authorization」与「令牌不存在/格式不对」两种，都是 invalid_token
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "invalid_token", "error_description": "missing or invalid authorization header",
		})
	default:
		// 身份云不可用：不自行放行
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "auth upstream unavailable",
		})
	}
}
