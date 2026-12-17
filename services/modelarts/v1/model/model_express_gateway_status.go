package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ExpressGatewayStatus 网络的ExpressGateway状态信息。
type ExpressGatewayStatus struct {

	// **参数解释**：ExpressGateway的当前状态。 **取值范围**：可选值如下： - Creating：创建中 - Active：正常 - Abnormal：不正常
	Status *string `json:"status,omitempty"`

	// **参数解释**：ExpressGateway状态异常时的原因描述。 **取值范围**：不涉及。
	Message *string `json:"message,omitempty"`
}

func (o ExpressGatewayStatus) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ExpressGatewayStatus struct{}"
	}

	return strings.Join([]string{"ExpressGatewayStatus", string(data)}, " ")
}
