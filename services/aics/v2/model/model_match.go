package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// Match 资源属性匹配条件，用于在标签过滤基础上进一步按资源名称或 ID 筛选。
type Match struct {

	// **参数解释**: 匹配字段名。 **约束限制**: 仅支持 resource_name 或 resource_id；传入其他字段将返回 400。同一请求中 key 不可重复。 **取值范围**:  - resource_name：按资源名称匹配。 - resource_id：按资源ID匹配。  **默认取值**: 不涉及。
	Key *string `json:"key,omitempty"`

	// **参数解释**: 与 key 对应的匹配值。 **约束限制**: 支持精确匹配或正则表达式，具体规则遵循 TMS 约定。 **取值范围**: 最大 255 个字符。 **默认取值**: 不涉及。
	Value *string `json:"value,omitempty"`
}

func (o Match) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Match struct{}"
	}

	return strings.Join([]string{"Match", string(data)}, " ")
}
