package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type ResourceItem struct {

	// **参数解释：** 资源ID。 **取值范围：** 不涉及。
	ResourceId *string `json:"resource_id,omitempty"`

	// **参数解释：** 资源详情。资源对象，用于扩展，默认为空。
	ResourceDetail *interface{} `json:"resource_detail,omitempty"`

	// **参数解释：** 标签列表。没有标签默认为空数组。 该字段为数组，每个元素包含标签键和标签值。
	Tags *[]Tag `json:"tags,omitempty"`

	// **参数解释：** 资源名称。没有默认为空字符串。 **取值范围：** 不涉及。
	ResourceName *string `json:"resource_name,omitempty"`
}

func (o ResourceItem) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ResourceItem struct{}"
	}

	return strings.Join([]string{"ResourceItem", string(data)}, " ")
}
