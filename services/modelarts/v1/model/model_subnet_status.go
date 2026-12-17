package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// SubnetStatus 子网的状态信息。
type SubnetStatus struct {

	// **参数解释**：子网的cidr。 **取值范围**：不涉及。
	Cidr string `json:"cidr"`

	// **参数解释**：子网的名称。 **取值范围**：不涉及。
	Name string `json:"name"`

	// **参数解释**：子网类型。 **取值范围**：可选值如下： - 空：普通子网 - baremetal-dedicated：裸金属专用子网 - clouddcn：CloudDCN子网
	Type *string `json:"type,omitempty"`

	// **参数解释**：子网的备注信息。 **取值范围**：不涉及。
	Remark *string `json:"remark,omitempty"`

	// **参数解释**：子网对应的network ID，取值可用于查询网络可用IP数量（network_id参数）。 **取值范围**：不涉及。
	NetworkId *string `json:"networkId,omitempty"`

	// **参数解释**：子网的当前状态。 **取值范围**：可选值如下： - Creating：子网创建中 - Active：子网正常 - Abnormal：子网不正常
	State string `json:"state"`

	// **参数解释**：子网状态异常时的原因描述。 **取值范围**：不涉及。
	Message *string `json:"message,omitempty"`
}

func (o SubnetStatus) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SubnetStatus struct{}"
	}

	return strings.Join([]string{"SubnetStatus", string(data)}, " ")
}
