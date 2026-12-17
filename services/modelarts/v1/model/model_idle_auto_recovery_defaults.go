package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// IdleAutoRecoveryDefaults **参数解释**：故障节点维修预授权。节点空闲判定默认配置参数。
type IdleAutoRecoveryDefaults struct {

	// **参数解释**：命名空间黑名单列表，黑名单内命名空间的 Pod 不参与空闲判定。
	NamespaceBlackList *[]string `json:"namespaceBlackList,omitempty"`

	// **参数解释**：Pod 名称黑名单列表，名称包含此处字段的 Pod 不参与空闲判定。
	PodBlackList *[]string `json:"podBlackList,omitempty"`

	// **参数解释**：是否排除 DaemonSet Pod（不参与空闲判定）。 **取值范围**：可选值如下：  - true：排除，DaemonSet Pod 作为系统Pod，不参与空闲判定。  - false：不排除，DaemonSet Pod 作为业务Pod，参与空闲判定。
	ExcludeDaemonSet *bool `json:"excludeDaemonSet,omitempty"`

	// **参数解释**：用户新增配置的黑名单最大条目数。默认为10项。
	MaxBlackListItems *int32 `json:"maxBlackListItems,omitempty"`
}

func (o IdleAutoRecoveryDefaults) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "IdleAutoRecoveryDefaults struct{}"
	}

	return strings.Join([]string{"IdleAutoRecoveryDefaults", string(data)}, " ")
}
