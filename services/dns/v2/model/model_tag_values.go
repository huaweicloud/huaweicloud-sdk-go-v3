package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type TagValues struct {

	// **参数解释：** 标签键，用于资源标签的分类管理。 **取值范围：** - 长度不超过128个字符。 - 取值可以包含任意语种字母、数字、空格，以及_ . : = + - @特殊字符。
	Key *string `json:"key,omitempty"`

	// **参数解释：** 标签值列表。 该字段为字符串数组，每个元素为一个标签值，与对应的标签键配合使用用于资源筛选。标签值长度不超过255个字符，取值可以包含任意语种字母、数字、空格，以及_ . : / = + - @特殊字符。
	Values *[]string `json:"values,omitempty"`
}

func (o TagValues) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "TagValues struct{}"
	}

	return strings.Join([]string{"TagValues", string(data)}, " ")
}
