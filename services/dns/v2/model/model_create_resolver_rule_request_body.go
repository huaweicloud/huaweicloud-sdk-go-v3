package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateResolverRuleRequestBody **参数解释：** 创建解析器转发规则请求，包含规则名称、转发域名、终端节点及转发模式等信息。 **约束限制：** 不涉及。
type CreateResolverRuleRequestBody struct {

	// **参数解释：** 规则名称。 **约束限制：** 不涉及。 **取值范围：** 1-64个字符，支持数字、字母、中文、_（下划线）、-（中划线）、.（点）。 **默认取值：** 不涉及。
	Name string `json:"name"`

	// **参数解释：** 域名。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	DomainName string `json:"domain_name"`

	// **参数解释：** 当前规则所属的终端节点ID。 获取方式：通过查询终端节点列表（ListEndpoints）接口获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	EndpointId string `json:"endpoint_id"`

	// **参数解释：** 规则的目标IP地址。 该字段为数组，每个元素包含IP地址。 **约束限制：** 不涉及。
	Ipaddresses []IpInfo `json:"ipaddresses"`
}

func (o CreateResolverRuleRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateResolverRuleRequestBody struct{}"
	}

	return strings.Join([]string{"CreateResolverRuleRequestBody", string(data)}, " ")
}
