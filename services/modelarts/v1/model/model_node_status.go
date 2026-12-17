package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NodeStatus 节点状态数据模型。
type NodeStatus struct {

	// **参数解释**：节点当前状态。 **取值范围**：可选值如下： - Available：节点可用。 - Creating：节点创建中。 - Deleting：节点删除中。 - Abnormal：节点异常。 - Checking: 节点自检中。
	Phase string `json:"phase"`

	// **参数解释**：节点所在的az。 **取值范围**：不涉及。
	Az *string `json:"az,omitempty"`

	// **参数解释**：节点的IP地址。 **取值范围**：不涉及。
	PrivateIp *string `json:"privateIp,omitempty"`

	// **参数解释**：节点的IPV6地址。 **取值范围**：不涉及。
	PrivateIpV6 *string `json:"privateIpV6,omitempty"`

	Resources *NodeResource `json:"resources"`

	AvailableResources *NodeResource `json:"availableResources"`

	RemainingResources *NodeResource `json:"remainingResources,omitempty"`

	// 节点异常原因。
	AbnormalReason *string `json:"abnormalReason,omitempty"`

	// 节点上运行中的工作负载数量。
	WorkloadCount *int32 `json:"workloadCount,omitempty"`

	// 同一批次超节点内节点上运行中的工作负载数量总和。
	WorkloadCountByBatch *int32 `json:"workloadCountByBatch,omitempty"`

	// 同一批次超节点内同一Slice内节点上运行中的工作负载数量总和。
	WorkloadCountBySpod *int32 `json:"workloadCountBySpod,omitempty"`

	// 碎片NPU/GPU卡数，节点上使用部分NPU/GPU卡，剩余未使用的卡计入碎片卡数，节点未被使用NPU/GPU的情况不计入碎片卡数。
	FragmentCards *string `json:"fragmentCards,omitempty"`

	// 同一批次超节点内节点碎片总和。
	FragmentCardsByBatch *string `json:"fragmentCardsByBatch,omitempty"`

	// 同一批次超节点内同一Slice内节点碎片总和。
	FragmentCardsBySpod *string `json:"fragmentCardsBySpod,omitempty"`

	// **参数解释**：节点上的插件状态信息。
	Plugins *[]NodePluginCondition `json:"plugins,omitempty"`

	Driver *NodeDriverStatus `json:"driver,omitempty"`

	Os *Osvo `json:"os,omitempty"`

	// **参数解释**：节点上存在的污点。
	Taints *[]Taint `json:"taints,omitempty"`

	RootVolume *VolumeVo `json:"rootVolume,omitempty"`

	// **参数解释**：节点上挂载的数据盘。
	DataVolumes *[]VolumeVo `json:"dataVolumes,omitempty"`

	// **参数解释**：节点被调度开关，用于控制是否接受新作业调度。 **取值范围**：可选值如下： - False：默认值，节点可正常调度。 - True：节点不可调度。
	Unschedulable *bool `json:"unschedulable,omitempty"`

	// **参数解释**：节点故障信息
	Faults *[]NodeFault `json:"faults,omitempty"`
}

func (o NodeStatus) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NodeStatus struct{}"
	}

	return strings.Join([]string{"NodeStatus", string(data)}, " ")
}
