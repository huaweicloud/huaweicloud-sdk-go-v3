package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type TagReq struct {

	// **参数解释：** 标签键。 **约束限制：** - 不能为空。 - 对于同一资源键的取值唯一。 - 首尾不能含有空格，不能以_sys_开头。  **取值范围：** - 长度不超过128个字符。 - 取值可以包含任意语种字母、数字、空格，以及_ . : = + - @特殊字符。  **默认取值：** 不涉及。
	Key string `json:"key"`

	// **参数解释：** 标签值。 **约束限制：** - 可以为空。  **取值范围：** - 长度不超过255个字符。 - 取值可以包含任意语种字母、数字、空格，以及_ . : / = + - @特殊字符。  **默认取值：** 不涉及。
	Value *string `json:"value,omitempty"`
}

func (o TagReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "TagReq struct{}"
	}

	return strings.Join([]string{"TagReq", string(data)}, " ")
}
