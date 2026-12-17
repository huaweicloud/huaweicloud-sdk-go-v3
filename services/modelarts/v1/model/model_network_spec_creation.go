package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NetworkSpecCreation 创建网络的期望信息。
type NetworkSpecCreation struct {

	// **参数解释**：是否启用ipv6，一旦开启，将不能关闭。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
	Ipv6enable *bool `json:"ipv6enable,omitempty"`

	// **参数解释**：网络的cidr。 **约束限制**：1 - 64字符，字母、数字和中划线。 **取值范围**：   - 172.16.0.0/12~24   - 192.168.0.0/16~24。 **默认取值**：不涉及。
	Cidr string `json:"cidr"`

	// **参数解释**：扩展网段列表，主网段IP不足时可添加扩展网段扩充MA网段。 **约束限制**：最多5个；仅支持IPv4；掩码范围为3~28；不能与主网段、预留网段及其他扩展网段重叠。 **取值范围**：不涉及。 **默认取值**：不涉及。
	ExtendCidrs *[]string `json:"extendCidrs,omitempty"`

	// **参数解释**：子网列表。创建时若未指定，系统默认以网络的cidr生成名为default-subnet的子网。 **约束限制**：子网名称不能重复；每个子网的cidr必须包含在网络cidr或某个扩展网段内，且子网间cidr不能重叠；至少包含一个普通子网。 **取值范围**：不涉及。 **默认取值**：不涉及。
	Subnets *[]Subnet `json:"subnets,omitempty"`

	ExpressGateway *ExpressGateway `json:"expressGateway,omitempty"`
}

func (o NetworkSpecCreation) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NetworkSpecCreation struct{}"
	}

	return strings.Join([]string{"NetworkSpecCreation", string(data)}, " ")
}
