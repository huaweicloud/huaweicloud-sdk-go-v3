package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NodeFragmentation 资源池/节点池内的NPU/GPU节点碎片统计。
type NodeFragmentation struct {

	// 参与统计的节点总数（含NPU/GPU卡的节点）。
	TotalNodes *int32 `json:"totalNodes,omitempty"`

	// 部分NPU/GPU被占用节点数。
	PartiallyAllocatedNodes *int32 `json:"partiallyAllocatedNodes,omitempty"`

	// 完整资源节点数（全部卡未用）。
	IdleNodes *int32 `json:"idleNodes,omitempty"`

	// 卡被全部使用的节点。
	FullyAllocatedNodes *int32 `json:"fullyAllocatedNodes,omitempty"`

	// 总NPU/GPU卡数。
	TotalCards *string `json:"totalCards,omitempty"`

	// 已用NPU/GPU卡数。
	UsedCards *string `json:"usedCards,omitempty"`

	// 碎片NPU/GPU卡数，节点上使用部分NPU/GPU卡，剩余未使用的卡计入碎片卡数，节点未被使用NPU/GPU的情况不计入碎片卡数。
	FragmentCards *string `json:"fragmentCards,omitempty"`

	// 完全空闲节点上的全部物理卡。
	IdleNodeCards *string `json:"idleNodeCards,omitempty"`

	// 节点池名称。
	NodePool *string `json:"nodePool,omitempty"`
}

func (o NodeFragmentation) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NodeFragmentation struct{}"
	}

	return strings.Join([]string{"NodeFragmentation", string(data)}, " ")
}
