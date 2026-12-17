package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type TagValuesReq struct {

	// **参数解释：** 标签键。 **约束限制：** key不能为空（搜索时不对此参数做校验）。 **取值范围：** - 长度不超过128个字符。 - 取值可以包含任意语种字母、数字、空格，以及_ . : = + - @特殊字符。 **默认取值：** 不涉及。
	Key *string `json:"key,omitempty"`

	// **参数解释：** 标签值列表。 该字段为字符串数组，每个元素为一个标签值，与对应的标签键配合使用用于资源筛选。标签值长度不超过255个字符，取值可以包含任意语种字母、数字、空格，以及_ . : / = + - @特殊字符。 **约束限制：** - &ast;为系统保留字符。 - 如果里面的value是以&ast;开头时，表示按照&ast;后面的值全模糊匹配。 - 如果values缺失，则表示匹配任意值。 - value之间为或的关系。
	Values *[]string `json:"values,omitempty"`
}

func (o TagValuesReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "TagValuesReq struct{}"
	}

	return strings.Join([]string{"TagValuesReq", string(data)}, " ")
}
