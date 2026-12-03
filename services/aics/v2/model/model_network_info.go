package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NetworkInfo 超节点规格&节点规格的业务网络规格信息
type NetworkInfo struct {

	// **参数解释**: 超节点规格&节点规格最大支持挂载的业务网卡数量。该参数用于限制可挂载的业务网卡上限，影响节点的网络扩展能力。 **取值范围**: 最小1，最大1024，不允许为0或负数。
	MaxInterfaceCount int32 `json:"max_interface_count"`

	// **参数解释**: 超节点规格&节点规格是否支持UBoE（Universal Blade Optical Ethernet）高速网络。该参数用于标识节点是否具备UBoE高速网络接入能力，影响节点的网络通信性能。 **取值范围**:  - true: 支持UBoE - false: 不支持UBoE
	UboeSupported *bool `json:"uboe_supported,omitempty"`
}

func (o NetworkInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NetworkInfo struct{}"
	}

	return strings.Join([]string{"NetworkInfo", string(data)}, " ")
}
