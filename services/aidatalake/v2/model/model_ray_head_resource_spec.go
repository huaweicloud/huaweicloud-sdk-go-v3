package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RayHeadResourceSpec **参数解释**：Ray Head资源配置。 **约束限制**：不涉及。
type RayHeadResourceSpec struct {

	// **参数解释**：CPU核数量，单位为毫核。 **约束限制**：不涉及。 **取值范围**：最小值为1000。 **默认取值**：不涉及。
	Cpu int32 `json:"cpu"`

	// **参数解释**：单个head内存大小，单位MB。 **约束限制**：不涉及。 **取值范围**：最小值为1024。 **默认取值**：不涉及。
	Memory int32 `json:"memory"`

	// **参数解释**：节点的GPU数量。 **约束限制**：不支持小于1的值或带小数部分的值（如0.5, 1.5）。 **取值范围**：需配置为大于等于1.0，且必须为整数值（如1.0, 2.0, 3.0, ...）。 **默认取值**：不涉及。
	Gpu *float64 `json:"gpu,omitempty"`

	// **参数解释**：head节点的NPU数量。 **约束限制**：不支持小数，必须为整数值（如0, 1.0, 2.0, 3.0, ...）。head不支持FlexNPU细粒度切分，即使enable_flexnpu为true也不能配置小数NPU。 **取值范围**：大于等于0，且必须为整数值。 **默认取值**：不涉及。
	Npu *float64 `json:"npu,omitempty"`

	// **参数解释**：FlexNPU计算核心百分比，仅在enable_flexnpu为true时生效。 **约束限制**：取值范围为1-100的整数字符串。 **默认取值**：不涉及。
	FlexnpuCorePercentage *string `json:"flexnpu-core.percentage,omitempty"`

	// **参数解释**：FlexNPU显存大小，单位128Mi，仅在enable_flexnpu为true时生效。 **约束限制**：取值范围为大于0的整数字符串。 **默认取值**：不涉及。
	FlexnpuMemory128mi *string `json:"flexnpu-memory.128mi,omitempty"`
}

func (o RayHeadResourceSpec) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RayHeadResourceSpec struct{}"
	}

	return strings.Join([]string{"RayHeadResourceSpec", string(data)}, " ")
}
