package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchOperateNodesRequestBody **参数解释** : 批量操作统一请求体。 **约束限制** : hypernode_ids和node_ids互斥，只能选择其中一种模式。 **取值范围** : 不涉及。 **默认取值** : 不涉及。
type BatchOperateNodesRequestBody struct {

	// **参数解释** : 超节点ID列表。 **约束限制** : 单次最多3个，与node_ids互斥。 **取值范围** : 不涉及。 **默认取值** : 不涉及。
	HypernodeIds *[]string `json:"hypernode_ids,omitempty"`

	// **参数解释** : 节点ID列表。 **约束限制** : 单次最多128个，与hypernode_ids互斥。 **取值范围** : 不涉及。 **默认取值** : 不涉及。
	NodeIds *[]string `json:"node_ids,omitempty"`
}

func (o BatchOperateNodesRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchOperateNodesRequestBody struct{}"
	}

	return strings.Join([]string{"BatchOperateNodesRequestBody", string(data)}, " ")
}
