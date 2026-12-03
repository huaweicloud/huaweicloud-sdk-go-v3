package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NodeNetworkInterface **参数解释** : VPC网口信息。 **取值范围** : 不涉及。
type NodeNetworkInterface struct {

	// **参数解释** : 服务器所在虚拟私有云ID。 **取值范围** : UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	VpcId *string `json:"vpc_id,omitempty"`

	// **参数解释** : 子网ID。 **取值范围** : UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	SubnetId *string `json:"subnet_id,omitempty"`

	// **参数解释** : 网卡ID。 **取值范围** : 长度1-128。
	PortId *string `json:"port_id,omitempty"`

	// **参数解释** : 是否主网卡。 **取值范围** :  - true - false
	IsPrimary *bool `json:"is_primary,omitempty"`

	// **参数解释** : 是否启用UBoE。 **取值范围** :  - true - false
	UboeEnable *bool `json:"uboe_enable,omitempty"`

	PublicIp *NodeNetworkInterfacePublicIp `json:"public_ip,omitempty"`
}

func (o NodeNetworkInterface) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NodeNetworkInterface struct{}"
	}

	return strings.Join([]string{"NodeNetworkInterface", string(data)}, " ")
}
