package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateResourceTagsRequest **参数解释**：更新资源标签的请求体。
type UpdateResourceTagsRequest struct {

	// **参数解释**：对资源标签的操作类型。 **约束限制**：不涉及。 **取值范围**：可选值如下：   - create：添加指定的资源标签。如果标签的key已经存在，则覆盖相应标签的value字段   - delete：删除指定的资源标签。移除资源上key和value都相等的资源标签   - reset：将资源上的资源标签重置为请求中的值 **默认取值**：不涉及。
	Action string `json:"action"`

	// **参数解释**：资源标签列表。只有action值为reset时允许为空。 **约束限制**：不涉及。
	Tags []Tag `json:"tags"`
}

func (o UpdateResourceTagsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateResourceTagsRequest struct{}"
	}

	return strings.Join([]string{"UpdateResourceTagsRequest", string(data)}, " ")
}
