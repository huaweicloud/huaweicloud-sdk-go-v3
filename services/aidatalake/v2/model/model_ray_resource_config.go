package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RayResourceConfig **参数解释**：Ray节点资源配置。 **约束限制**：仅提交作业到RayJob端点时配置。
type RayResourceConfig struct {
	HeadResourceSpec *RayHeadResourceSpec `json:"head_resource_spec"`

	// **参数解释**：worker资源配置。 **约束限制**：仅提交作业到RayJob端点时配置。
	WorkerResourceSpec []RayWorkerResourceSpec `json:"worker_resource_spec"`

	// **参数解释**：是否开启FlexNPU能力。 **约束限制**：开启后支持使用百分比的NPU卡显存和计算core。 **取值范围**：   - true：开启FlexNPU。   - false：关闭FlexNPU。 **默认取值**：false。
	EnableFlexnpu *bool `json:"enable_flexnpu,omitempty"`
}

func (o RayResourceConfig) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RayResourceConfig struct{}"
	}

	return strings.Join([]string{"RayResourceConfig", string(data)}, " ")
}
