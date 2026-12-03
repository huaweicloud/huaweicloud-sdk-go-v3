package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// TagKv 标签键值对。
type TagKv struct {

	// **参数解释**: 标签键。 **约束限制**: 不能以_sys_开头；首尾不能为空白字符。 **取值范围**: 最大128个Unicode字符。只能由大小写字母、数字、中文、空格及\"_\"、\"-\"、\".\"、\":\"、\"/\"、\"=\"、\"+\"、\"@\"组成。 **默认取值**: 不涉及。
	Key string `json:"key"`

	// **参数解释**: 标签值。 **约束限制**: 创建/更新标签时必填，可为空字符串（\"\"），但不能为 null 或缺省； 删除标签时可不传（删除只需 key）。 **取值范围**: 最大255个Unicode字符。只能由大小写字母、数字、中文、空格及\"_\"、\"-\"、\".\"、\":\"、\"/\"、\"=\"、\"+\"、\"@\"、\"&\"组成。 **默认取值**: 不涉及。
	Value *string `json:"value,omitempty"`
}

func (o TagKv) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "TagKv struct{}"
	}

	return strings.Join([]string{"TagKv", string(data)}, " ")
}
