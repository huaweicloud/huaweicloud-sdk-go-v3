package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type ShowResolverRuleRespParam struct {

	// **参数解释：** 转发规则的ID。 **取值范围：** 不涉及。
	Id *string `json:"id,omitempty"`

	// **参数解释：** 规则名称。 **取值范围：** 不涉及。
	Name *string `json:"name,omitempty"`

	// **参数解释：** 域名。 **取值范围：** 不涉及。
	DomainName *string `json:"domain_name,omitempty"`

	// **参数解释：** 当前规则所属的终端节点ID。 **取值范围：** 不涉及。
	EndpointId *string `json:"endpoint_id,omitempty"`

	// **参数解释：** 资源状态。 **取值范围：** - ACTIVE：正常 - PENDING_CREATE：创建中 - PENDING_DELETE：删除中 - ERROR：失败
	Status *string `json:"status,omitempty"`

	// **参数解释：** 规则类型，预留字段，当前默认为FORWARD。 **取值范围：** - FORWARD：转发规则（当前仅支持此取值）。
	RuleType *string `json:"rule_type,omitempty"`

	// **参数解释：** 当前规则下的IP地址数量。 **取值范围：** 不涉及。
	IpaddressCount *int32 `json:"ipaddress_count,omitempty"`

	// **参数解释：** 规则的目标IP地址。 该字段为数组，每个元素包含IP地址。
	Ipaddresses *[]IpValue `json:"ipaddresses,omitempty"`

	// **参数解释：** 关联的VPC信息。
	Routers *[]Router `json:"routers,omitempty"`

	// **参数解释：** 创建时间。 使用UTC+0时间格式，格式为yyyy-MM-dd'T'HH:mm:ss.SSS，例如：2023-01-01T12:00:00.000。 **取值范围：** 不涉及。
	CreateTime *string `json:"create_time,omitempty"`

	// **参数解释：** 更新时间。 使用UTC+0时间格式，格式为yyyy-MM-dd'T'HH:mm:ss.SSS，例如：2023-01-01T12:00:00.000。 **取值范围：** 不涉及。
	UpdateTime *string `json:"update_time,omitempty"`
}

func (o ShowResolverRuleRespParam) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowResolverRuleRespParam struct{}"
	}

	return strings.Join([]string{"ShowResolverRuleRespParam", string(data)}, " ")
}
