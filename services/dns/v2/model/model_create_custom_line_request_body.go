package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateCustomLineRequestBody **参数解释：** 创建自定义线路请求，包含自定义线路名称及IP地址段。 **约束限制：** 不涉及。
type CreateCustomLineRequestBody struct {

	// **参数解释：** 解析线路名称。 **约束限制：** 租户内，解析线路名称是唯一的。 **取值范围：** 长度限制为1~80个字符，只允许包含中文、字母、数字、'-'、'_'、'.'字符。 **默认取值：** 不涉及。
	Name string `json:"name"`

	// **参数解释：** IP地址段。 该字段为字符串数组，每个元素为一个IP地址段，用于自定义线路的IP解析范围。 **约束限制：** - 以“-”分隔，小IP地址在前，大IP地址在后。 - IP段之间不能有交叉。 - 当只有一个IP时，填写IP1-IP1。 - 目前只支持IPv4。 - 最多支持50个。
	IpSegments []string `json:"ip_segments"`

	// **参数解释：** 自定义线路的描述信息。 **约束限制：** 不涉及。 **取值范围：** 长度不超过255个字符。 **默认取值：** 空。
	Description *string `json:"description,omitempty"`
}

func (o CreateCustomLineRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateCustomLineRequestBody struct{}"
	}

	return strings.Join([]string{"CreateCustomLineRequestBody", string(data)}, " ")
}
