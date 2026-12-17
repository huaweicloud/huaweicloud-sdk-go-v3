package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NetworkStatus 资源池状态信息。
type NetworkStatus struct {

	// **参数解释**：网络资源的当前状态。 **取值范围**：可选值如下： - Creating：网络创建中。 - Active：网络正常。 - Abnormal：网络异常。
	Phase string `json:"phase"`

	// **参数解释**：网络异常原因的描述信息。 **取值范围**：不涉及。
	Message *string `json:"message,omitempty"`

	// **参数解释**：网络是否已启用ipv6。 **取值范围**：不涉及。
	Ipv6enable *bool `json:"ipv6enable,omitempty"`

	// **参数解释**：网络对应的VPC ID。 **取值范围**：不涉及。
	VpcId *string `json:"vpcId,omitempty"`

	// **参数解释**：已添加的扩展网段列表。 **取值范围**：不涉及。
	ExtendCidrs *[]string `json:"extendCidrs,omitempty"`

	// **参数解释**：网络中子网的状态信息列表。
	Subnets *[]SubnetStatus `json:"subnets,omitempty"`

	ExpressGateway *ExpressGatewayStatus `json:"expressGateway,omitempty"`

	ConnectionStatus *NetworkConnectionStatus `json:"connectionStatus,omitempty"`
}

func (o NetworkStatus) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NetworkStatus struct{}"
	}

	return strings.Join([]string{"NetworkStatus", string(data)}, " ")
}
