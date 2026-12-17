package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type Match struct {

	// **参数解释：** 搜索条件的字段名称，用于指定按哪个字段进行搜索匹配。 **约束限制：** 不涉及。 **取值范围：** - resource_name：资源名称，按资源名称进行搜索匹配。  **默认取值：** 不涉及。
	Key string `json:"key"`

	// **参数解释：** 搜索条件的字段值，用于匹配资源的对应字段内容。 **约束限制：** 不涉及。 **取值范围：** 每个值最大长度255个unicode字符。 **默认取值：** 不涉及。
	Value *string `json:"value,omitempty"`
}

func (o Match) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Match struct{}"
	}

	return strings.Join([]string{"Match", string(data)}, " ")
}
