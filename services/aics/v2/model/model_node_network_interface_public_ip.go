package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NodeNetworkInterfacePublicIp **参数解释** : 弹性公网IP信息。 **取值范围** : 不涉及。
type NodeNetworkInterfacePublicIp struct {

	// **参数解释** : 弹性公网IP ID。 **取值范围** : UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	Id *string `json:"id,omitempty"`

	// **参数解释** : 弹性公网IP地址。 **取值范围** : 长度1-128。
	IpAddress *string `json:"ip_address,omitempty"`
}

func (o NodeNetworkInterfacePublicIp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NodeNetworkInterfacePublicIp struct{}"
	}

	return strings.Join([]string{"NodeNetworkInterfacePublicIp", string(data)}, " ")
}
