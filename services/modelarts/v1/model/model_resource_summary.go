package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type ResourceSummary struct {
	Cpu *CpuResource `json:"cpu,omitempty"`

	// **参数解释：** GPU资源列表。 **取值范围：** 不涉及。
	Gpu *[]ResourceQuantity `json:"gpu,omitempty"`

	// **参数解释：** NPU资源列表。 **取值范围：** 不涉及。
	Npu *[]ResourceQuantity `json:"npu,omitempty"`

	Memory *MemoryResource `json:"memory,omitempty"`
}

func (o ResourceSummary) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ResourceSummary struct{}"
	}

	return strings.Join([]string{"ResourceSummary", string(data)}, " ")
}
