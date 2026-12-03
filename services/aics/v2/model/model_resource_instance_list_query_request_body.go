package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ResourceInstanceListQueryRequestBody 按标签检索资源实例时的过滤条件，用于统计与分页列表接口。
type ResourceInstanceListQueryRequestBody struct {

	// **参数解释**: 是否仅查询未绑定任何标签的资源。 **约束限制**: 为 true 时返回所有不带标签的资源，此时忽略 tags 字段；为 false 或未指定时该条件不生效。 **取值范围**:  - true：仅查询未绑定任何标签的资源。 - false：查询所有资源。  **默认取值**: false。
	WithoutAnyTag *bool `json:"without_any_tag,omitempty"`

	// **参数解释**: 按标签过滤资源。 **约束限制**: 最多指定 20 个标签键，每个键下最多 64 个取值；多个标签键之间为“与”关系，同一键下多个取值为“或”关系；若某键的 values 为空数组，表示仅按该键是否存在进行过滤。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	Tags *[]FilterTag `json:"tags,omitempty"`

	// **参数解释**: 按资源名称或资源 ID 等属性进行附加匹配，可与标签条件组合使用。 **约束限制**: key 仅支持 resource_name 或 resource_id，且不可重复（resource_name、resource_id 各自最多出现一次）。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	Matches *[]Match `json:"matches,omitempty"`
}

func (o ResourceInstanceListQueryRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ResourceInstanceListQueryRequestBody struct{}"
	}

	return strings.Join([]string{"ResourceInstanceListQueryRequestBody", string(data)}, " ")
}
