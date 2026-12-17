package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NodePluginCondition 节点插件安装信息
type NodePluginCondition struct {

	// **参数解释**：节点安装插件名称
	Name *string `json:"name,omitempty"`

	// **参数解释**：节点安装插件版本
	Version *string `json:"version,omitempty"`

	// **参数解释**：节点安装插件当前状态 **取值范围**：可选值如下： Running：运行中 Pending：待安装 Updating：升级中 Abnormal：状态异常 Deleting：删除中
	Phase *string `json:"phase,omitempty"`

	// **参数解释**：节点安装插件进入当前状态的原因描述
	Reason *string `json:"reason,omitempty"`
}

func (o NodePluginCondition) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NodePluginCondition struct{}"
	}

	return strings.Join([]string{"NodePluginCondition", string(data)}, " ")
}
