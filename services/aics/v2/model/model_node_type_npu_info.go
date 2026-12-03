package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NodeTypeNpuInfo 节点规格的NPU规格信息。与超节点规格的NpuInfo不同，节点规格不包含topology字段， 因为节点规格是单节点维度，不涉及NPU集群的拓扑结构。
type NodeTypeNpuInfo struct {

	// **参数解释**: NPU设备型号，用于标识NPU的具体产品型号，决定NPU的计算能力和特性。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	Name string `json:"name"`

	// **参数解释**: 节点规格中NPU设备数量。该参数用于描述NPU算力规模。 **取值范围**: 最小1，最大64。
	Count int32 `json:"count"`

	ClusterNetworkInfo *ClusterNetworkInfo `json:"cluster_network_info"`

	MemoryInfo *MemoryInfo `json:"memory_info"`

	// **参数解释**: NPU设备的峰值算力信息列表，每个元素包含一种精度类型及其对应的算力值和单位。该参数用于描述NPU在不同精度下的峰值计算性能。 **取值范围**: 列表长度1-16。
	PeakCompute []PeakCompute `json:"peak_compute"`

	// **参数解释**: NPU设备的显存带宽，单位为GB/s。该参数用于描述NPU显存的数据传输速率，影响大规模模型训练时的数据吞吐能力。 **取值范围**: 以实际设备为准，数值限制为1-99999999。
	BandwidthGbs int64 `json:"bandwidth_gbs"`
}

func (o NodeTypeNpuInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NodeTypeNpuInfo struct{}"
	}

	return strings.Join([]string{"NodeTypeNpuInfo", string(data)}, " ")
}
