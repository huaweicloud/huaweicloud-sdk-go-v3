package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// Resource 资源实例信息，用于按标签检索时的列表返回项。
type Resource struct {

	// **参数解释**: 资源实例 ID。 **取值范围**: 最大 128 个字符。
	ResourceId *string `json:"resource_id,omitempty"`

	// **参数解释**: 资源实例名称。 **取值范围**: 最大 256 个字符。
	ResourceName *string `json:"resource_name,omitempty"`

	// **参数解释**: 该资源实例上绑定的用户标签列表。 **取值范围**: 不涉及。
	Tags *[]TagKv `json:"tags,omitempty"`

	ResourceDetail *ResourceDetail `json:"resource_detail,omitempty"`
}

func (o Resource) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Resource struct{}"
	}

	return strings.Join([]string{"Resource", string(data)}, " ")
}
