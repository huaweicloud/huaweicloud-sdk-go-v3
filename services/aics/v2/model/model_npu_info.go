package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NpuInfo 超节点规格&节点规格的NPU规格信息
type NpuInfo struct {

	// **参数解释**: NPU设备型号，用于标识NPU的具体产品型号，决定NPU的计算能力和特性。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	Name string `json:"name"`

	// **参数解释**: 超节点规格&节点规格中NPU设备数量。该参数用于描述NPU算力规模。 **取值范围**: 最小1，最大64。
	Count int32 `json:"count"`

	ClusterNetworkInfo *ClusterNetworkInfo `json:"cluster_network_info"`

	// **参数解释**: NPU集群的拓扑结构，形式为MxN，其中M表示行数，N表示列数。该参数用于描述NPU设备之间的互联拓扑关系，影响NPU集群的通信效率。 **取值范围**: 格式为MxN，M和N均为正整数。
	Topology *string `json:"topology,omitempty"`

	MemoryInfo *MemoryInfo `json:"memory_info"`

	// **参数解释**: NPU设备的峰值算力信息列表，每个元素包含一种精度类型及其对应的算力值和单位。该参数用于描述NPU在不同精度下的峰值计算性能。 **取值范围**: 列表长度1-16。
	PeakCompute []PeakCompute `json:"peak_compute"`

	// **参数解释**: NPU设备的显存带宽，单位为GB/s。该参数用于描述NPU显存的数据传输速率，影响大规模模型训练时的数据吞吐能力。 **取值范围**: 以实际设备为准，数值限制为1-99999999。
	BandwidthGbs int64 `json:"bandwidth_gbs"`
}

func (o NpuInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NpuInfo struct{}"
	}

	return strings.Join([]string{"NpuInfo", string(data)}, " ")
}
