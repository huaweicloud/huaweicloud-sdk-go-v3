package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ResourceTag 资源标签。
type ResourceTag struct {

	// **参数解释**：标签键。 **约束限制**：必选。同一资源的标签键不可重复，键名不能以 _sys_ 开头。 **取值范围**：长度 1-36，允许中文、字母、数字、空格与 _ . : = + - @。 **默认取值**：不涉及。
	Key string `json:"key"`

	// **参数解释**：标签值。 **约束限制**：可选，允许为空串。 **取值范围**：长度 0-43，允许中文、字母、数字、空格与 _ . : / = + - @。 **默认取值**：不涉及。
	Value *string `json:"value,omitempty"`
}

func (o ResourceTag) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ResourceTag struct{}"
	}

	return strings.Join([]string{"ResourceTag", string(data)}, " ")
}
