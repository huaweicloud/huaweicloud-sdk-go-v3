package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NodeFault 节点故障信息
type NodeFault struct {

	// **参数解释**：故障码
	Code *string `json:"code,omitempty"`

	// **参数解释**：故障实例名称
	AnomalyName *string `json:"anomalyName,omitempty"`
}

func (o NodeFault) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NodeFault struct{}"
	}

	return strings.Join([]string{"NodeFault", string(data)}, " ")
}
