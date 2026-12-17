package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NodeDriverStatus 节点的驱动状态，GPU或者NPU节点上包含该信息。
type NodeDriverStatus struct {

	// **参数解释**：节点上驱动的版本号。 **取值范围**：不涉及。
	Version string `json:"version"`

	// **参数解释**：节点驱动的状态。 **取值范围**：可选值如下： - Pending：等待中，节点驱动等待安装。 - Running：运行中，节点驱动运行中。 - Updating：更新中，节点驱动正在安装或者升级中。 - Abnormal：异常，节点驱动异常。
	Phase string `json:"phase"`
}

func (o NodeDriverStatus) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NodeDriverStatus struct{}"
	}

	return strings.Join([]string{"NodeDriverStatus", string(data)}, " ")
}
