package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NodeTypeNodeInfo 节点信息
type NodeTypeNodeInfo struct {
	CpuInfo *CpuInfo `json:"cpu_info"`

	MemoryInfo *MemoryInfo `json:"memory_info"`

	// **参数解释**: 节点的本地磁盘规格信息列表，包含本地盘类型、数量和容量等配置。 **取值范围**: 列表长度1-30。
	LocalDiskInfos *[]LocalDiskInfo `json:"local_disk_infos,omitempty"`
}

func (o NodeTypeNodeInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NodeTypeNodeInfo struct{}"
	}

	return strings.Join([]string{"NodeTypeNodeInfo", string(data)}, " ")
}
