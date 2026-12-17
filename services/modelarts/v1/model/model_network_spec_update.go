package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NetworkSpecUpdate 网络资源描述更新信息。
type NetworkSpecUpdate struct {

	// **参数解释**：是否启用ipv6，一旦开启，将不能关闭。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
	Ipv6enable *bool `json:"ipv6enable,omitempty"`

	// **参数解释**：扩展网段列表，更新时支持新增或删除扩展网段；删除的扩展网段下不能仍有子网使用。 **约束限制**：最多5个；仅支持IPv4；掩码范围为3~28；新增的扩展网段不能与主网段、预留网段、其他扩展网段以及已打通的对端VPC网段重叠。 **取值范围**：不涉及。 **默认取值**：不涉及。
	ExtendCidrs *[]string `json:"extendCidrs,omitempty"`

	// **参数解释**：子网列表，更新时支持新增或删除子网；删除的子网需未被资源池或其他网络资源使用，且无业务端口占用。 **约束限制**：子网名称不能重复；子网cidr一旦创建不可修改，新增子网的cidr必须包含在网络cidr或某个扩展网段内，且子网间cidr不能重叠；至少包含一个普通子网。 **取值范围**：不涉及。 **默认取值**：不涉及。
	Subnets *[]Subnet `json:"subnets,omitempty"`

	ExpressGateway *ExpressGateway `json:"expressGateway,omitempty"`

	Connection *NetworkConnection `json:"connection,omitempty"`
}

func (o NetworkSpecUpdate) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NetworkSpecUpdate struct{}"
	}

	return strings.Join([]string{"NetworkSpecUpdate", string(data)}, " ")
}
