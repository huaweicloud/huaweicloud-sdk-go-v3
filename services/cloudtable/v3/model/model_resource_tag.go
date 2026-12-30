package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ResourceTag **参数解释**：资源标签。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type ResourceTag struct {

	// **参数解释**：标签键。 **约束限制**：同一资源的标签键不可重复，键名不能以sys开头。 **取值范围**：只能由中文、字母、数字、空格与 _ . : = + - @组成，且长度为1-36个字符。 **默认取值**：不涉及
	Key string `json:"key"`

	// **参数解释**：标签值。 **约束限制**：允许为空串。 **取值范围**：只能由中文、字母、数字、空格与 _ . : / = + - @组成，且长度为0-43个字符。 **默认取值**：不涉及
	Value *string `json:"value,omitempty"`
}

func (o ResourceTag) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ResourceTag struct{}"
	}

	return strings.Join([]string{"ResourceTag", string(data)}, " ")
}
