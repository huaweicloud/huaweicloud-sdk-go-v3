package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NetworkTopologyNode 资源池网络拓扑节点信息。
type NetworkTopologyNode struct {

	// 拓扑层级类型,可扩展。当前取值如下： - roce：参数面网络 - superpod：超平面网络 - rack：机柜（仅A5机型存在）
	Type string `json:"type"`

	// 该层级下所有节点总数。
	Count int32 `json:"count"`

	// 该层级下可用节点数（状态为Available且非HA冗余的节点）。
	AvailableCount int32 `json:"availableCount"`

	// 资源规格名称。
	Resourceflavor string `json:"resourceflavor"`

	// 对应的节点标签键。
	Labelkey string `json:"labelkey"`

	// 对应的节点标签值。
	Labelvalue string `json:"labelvalue"`

	// 子拓扑节点列表。
	Subs *[]NetworkTopologyNode `json:"subs,omitempty"`
}

func (o NetworkTopologyNode) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NetworkTopologyNode struct{}"
	}

	return strings.Join([]string{"NetworkTopologyNode", string(data)}, " ")
}
