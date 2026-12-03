package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CpuInfo 超节点规格&节点规格的CPU规格信息
type CpuInfo struct {

	// **参数解释**: 超节点规格&节点规格的vCPU数量。该参数用于描述单个计算节点的CPU算力，影响节点的计算性能。 **取值范围**: 最小1，最大99999，不超过实际机型支持上限。
	Vcpus int32 `json:"vcpus"`
}

func (o CpuInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CpuInfo struct{}"
	}

	return strings.Join([]string{"CpuInfo", string(data)}, " ")
}
