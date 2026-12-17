package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateResolverRuleRequestBody **参数解释：** 修改解析器转发规则请求，包含待修改的规则名称、转发域名及IP地址等信息。 **约束限制：** 不涉及。
type UpdateResolverRuleRequestBody struct {

	// **参数解释：** 规则名称。 **约束限制：** 不涉及。 **取值范围：** 1-64个字符，支持数字、字母、中文、_（下划线）、-（中划线）、.（点）。 **默认取值：** 不涉及。
	Name *string `json:"name,omitempty"`

	// **参数解释：** 规则的目标IP地址。 该字段为数组，每个元素包含IP地址。 **约束限制：** 不涉及。
	Ipaddresses *[]IpInfo `json:"ipaddresses,omitempty"`
}

func (o UpdateResolverRuleRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateResolverRuleRequestBody struct{}"
	}

	return strings.Join([]string{"UpdateResolverRuleRequestBody", string(data)}, " ")
}
