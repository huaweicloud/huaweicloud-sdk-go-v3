package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// MemoryInfo 超节点规格&节点规格的内存规格信息
type MemoryInfo struct {

	// **参数解释**: 内存大小，单位为GB。该参数用于描述计算节点或NPU的内存容量，影响节点的数据处理能力。 **取值范围**: 最小1，最大99999，以实际设备参数为准。
	SizeGb int64 `json:"size_gb"`
}

func (o MemoryInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "MemoryInfo struct{}"
	}

	return strings.Join([]string{"MemoryInfo", string(data)}, " ")
}
