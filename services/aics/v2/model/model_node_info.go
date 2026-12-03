package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NodeInfo 超节点中的计算节点信息
type NodeInfo struct {

	// **参数解释**: 超节点中包含的计算节点总数。该参数用于描述超节点的计算规模，决定超节点可提供的计算能力。 **取值范围**: 以实际物理设备为准。数值范围是1到100000。
	Count int32 `json:"count"`

	CpuInfo *CpuInfo `json:"cpu_info"`

	MemoryInfo *MemoryInfo `json:"memory_info"`

	// **参数解释**: 计算节点的本地磁盘规格信息列表，包含本地盘类型、数量和容量等配置。 **取值范围**: 列表长度1-30。
	LocalDiskInfos *[]LocalDiskInfo `json:"local_disk_infos,omitempty"`
}

func (o NodeInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NodeInfo struct{}"
	}

	return strings.Join([]string{"NodeInfo", string(data)}, " ")
}
