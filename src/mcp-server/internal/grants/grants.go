// Package grants 是「谁（sub）可以代表哪些客户（customer_id）」的授权表。
//
// 为什么这张表在 qtdata 侧：auth 里没有客户实体，`sub` 是操作人、`customer_id`
// 是服务对象，一个人替三家客户做事时 sub 顶不了 customer_id。代表权是业务语义，
// 不进身份系统（见连接器 README「账号标识与客户号」）。
//
// fail-closed：表没配、文件不存在、sub 没登记——一律拒绝。run_blueprint 在服务端
// 真执行命令，宁可上线前先把表建好，也不裸信请求体。
package grants

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Table 是 sub → 可代表的客户编号列表。
type Table map[string][]string

// Load 读 JSON 文件（{"<sub>": ["customer-1", ...]}）。path 为空返回空表（全部拒绝）。
func Load(path string) (Table, error) {
	if path == "" {
		return Table{}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取授权表 %s: %w", path, err)
	}
	var t Table
	if err := json.Unmarshal(data, &t); err != nil {
		return nil, fmt.Errorf("解析授权表 %s: %w", path, err)
	}
	return t, nil
}

// Allows 判断 sub 是否可代表该客户。customerID 为空一律 false。
func (t Table) Allows(sub, customerID string) bool {
	sub = strings.TrimSpace(sub)
	customerID = strings.TrimSpace(customerID)
	if sub == "" || customerID == "" {
		return false
	}
	for _, c := range t[sub] {
		if strings.TrimSpace(c) == customerID {
			return true
		}
	}
	return false
}
