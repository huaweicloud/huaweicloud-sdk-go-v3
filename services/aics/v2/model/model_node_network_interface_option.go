package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type NodeNetworkInterfaceOption struct {

	// **参数解释**: 是否开启IPv6。 **约束限制**: 不涉及。 **取值范围**:  - true: 开启IPv6。 - false: 不开启IPv6。  **默认取值**: false。
	Ipv6Enable *bool `json:"ipv6_enable,omitempty"`

	// **参数解释**: 安全组ID列表。 **约束限制**: 不涉及。 **取值范围**: 安全组数量为0-20。可通过VPC安全组控制台获取。 **默认取值**: 不涉及。
	SecurityGroups *[]string `json:"security_groups,omitempty"`

	// **参数解释**: 子网ID。 **约束限制**: 所有的subnet_id需要归属同一个VPC。 **取值范围**: UUID格式。可通过VPC子网控制台获取。 **默认取值**: 不涉及。
	SubnetId string `json:"subnet_id"`

	// **参数解释**: 是否使能UBoE。如果为true，节点将创建并挂载UBoE高速port。 **约束限制**: 第一个interface（主网卡）无法使能UBoE。 **取值范围**:  - true: 使能UBoE。 - false: 不使能UBoE。  **默认取值**: false。
	UboeEnable *bool `json:"uboe_enable,omitempty"`
}

func (o NodeNetworkInterfaceOption) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NodeNetworkInterfaceOption struct{}"
	}

	return strings.Join([]string{"NodeNetworkInterfaceOption", string(data)}, " ")
}
