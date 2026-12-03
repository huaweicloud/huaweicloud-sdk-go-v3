package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// FilterTag 标签过滤条件。
type FilterTag struct {

	// **参数解释**: 标签键。 **约束限制**: 不能以_sys_开头；首尾不能为空白字符。 **取值范围**: 最大128个Unicode字符，只能由大小写字母、数字、中文、空格及\"_\"、\"-\"、\".\"、\":\"、\"/\"、\"=\"、\"+\"、\"@\"组成。 **默认取值**: 不涉及。
	Key string `json:"key"`

	// **参数解释**: 标签取值列表。 **约束限制**: 为空数组时表示仅匹配存在该标签键的资源，不限定取值。 **取值范围**: 每个取值最大255个Unicode字符；最多64个取值，只能由大小写字母、数字、中文、空格及\"_\"、\"-\"、\".\"、\":\"、\"/\"、\"=\"、\"+\"、\"@\"组成。 **默认取值**: 不涉及。
	Values []string `json:"values"`
}

func (o FilterTag) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "FilterTag struct{}"
	}

	return strings.Join([]string{"FilterTag", string(data)}, " ")
}
