package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// IdleAutoRecovery 故障节点维修预授权配置。 **参数解释**：故障节点维修预授权配置。开启后，将在故障节点无业务时按配置的 action 自动授权事件，无需人工授权。 **约束限制**：主要用于资源池 PoolResource 及节点池配置。
type IdleAutoRecovery struct {

	// **参数解释**：自动授权的维修动作列表。节点故障产生计划事件时，若计划事件类型在列表中则自动授权。 **取值范围**：可选值如下：   - node_reboot：节点重启   - system_maintenance：系统维修   - localdisk_recovery：本地盘恢复
	Actions []string `json:"actions"`

	// **参数解释**：自动授权触发模式。 **取值范围**：可选值如下：  - idle：空闲时自动授权，节点无业务负载时才触发
	Mode string `json:"mode"`

	// **参数解释**：用户自定义 Pod 名称黑名单列表。名称包含此处字符串的 Pod 不纳入无业务判定范围。 **取值范围**：Pod 名称仅支持小写字母、数字、中划线和点号，以字母或数字开头和结尾，最长 253 个字符 **约束限制**：用户自定义黑名单字段最多可配置 maxBlackListItems 项，默认10项。
	PodBlackList *[]string `json:"podBlackList,omitempty"`

	// **参数解释**：用户自定义命名空间黑名单列表。黑名单内命名空间的 Pod 不参与空闲判定。 **取值范围**：命名空间仅支持小写字母、数字和中划线，以字母或数字开头和结尾，最长 63 个字符 **约束限制**：用户自定义黑名单字段最多可配置 maxBlackListItems 项。默认10项。
	NamespaceBlackList *[]string `json:"namespaceBlackList,omitempty"`
}

func (o IdleAutoRecovery) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "IdleAutoRecovery struct{}"
	}

	return strings.Join([]string{"IdleAutoRecovery", string(data)}, " ")
}
