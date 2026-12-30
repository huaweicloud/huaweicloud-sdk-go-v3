package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RayWorkerResourceSpec **参数解释**：Ray Worker资源配置。 **约束限制**：不涉及。
type RayWorkerResourceSpec struct {

	// **参数解释**：CPU核数量，单位为毫核。 **约束限制**：不涉及。 **取值范围**：最小值为1000。 **默认取值**：不涉及。
	Cpu int32 `json:"cpu"`

	// **参数解释**：内存大小，单位MB。 **约束限制**：不涉及。 **取值范围**：最小值为1024。 **默认取值**：不涉及。
	Memory int32 `json:"memory"`

	// **参数解释**：节点的GPU数量。 **约束限制**：不支持小于1的值或带小数部分的值（如0.5, 1.5）。 **取值范围**：需配置为大于等于1.0，且必须为整数值（如1.0, 2.0, 3.0, ...）。 **默认取值**：不涉及。
	Gpu *float64 `json:"gpu,omitempty"`

	// **参数解释**：节点的NPU数量。 **约束限制**：   - enable_flexnpu=false（默认）时，不支持小数，必须为整数值（如0, 1.0, 2.0, 3.0, ...）。   - enable_flexnpu=true时，支持0到1之间的小数（如0.5表示半颗NPU），作为FlexNPU配额触发细粒度切分；也支持大于等于1.0的整数值。不配置NPU时填0。 **取值范围**：大于等于0。 **默认取值**：不涉及。
	Npu *float64 `json:"npu,omitempty"`

	// **参数解释**：Worker副本数量。 **约束限制**：不涉及。 **取值范围**：0~64。 **默认取值**：不涉及。
	WorkerReplicas int32 `json:"worker_replicas"`

	// **参数解释**：是否开启worker节点的弹性伸缩。 **约束限制**：不涉及。 **取值范围**：可选值有：   - true：开启弹性伸缩。取该值时worker_min_replicas和worker_max_replicas必须设置。   - false：不开启弹性伸缩。取该值时worker_replicas必须设置。 **默认取值**：false。
	EnableAutoscaling *bool `json:"enable_autoscaling,omitempty"`

	// **参数解释**：Worker最小副本数量。 **约束限制**：不涉及。 **取值范围**：0~64。 **默认取值**：不涉及。
	WorkerMinReplicas *int32 `json:"worker_min_replicas,omitempty"`

	// **参数解释**：Worker最大副本数量。 **约束限制**：不涉及。 **取值范围**：1~64。 **默认取值**：不涉及。
	WorkerMaxReplicas *int32 `json:"worker_max_replicas,omitempty"`

	// **参数解释**：FlexNPU计算核心百分比，仅在enable_flexnpu为true时生效。 **约束限制**：取值范围为1-100的整数字符串。 **默认取值**：不涉及。
	FlexnpuCorePercentage *string `json:"flexnpu-core.percentage,omitempty"`

	// **参数解释**：FlexNPU显存大小，单位128Mi，仅在enable_flexnpu为true时生效。 **约束限制**：取值范围为大于0的整数字符串。 **默认取值**：不涉及。
	FlexnpuMemory128mi *string `json:"flexnpu-memory.128mi,omitempty"`
}

func (o RayWorkerResourceSpec) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RayWorkerResourceSpec struct{}"
	}

	return strings.Join([]string{"RayWorkerResourceSpec", string(data)}, " ")
}
