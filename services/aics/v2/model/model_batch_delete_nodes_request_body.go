package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeleteNodesRequestBody **参数解释**: 批量删除按需节点请求体。 **约束限制**: 仅支持按node_ids删除独立节点，不支持按hypernode_ids删除。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
type BatchDeleteNodesRequestBody struct {

	// **参数解释**: 待删除的节点ID列表。 **约束限制**: 单次最多删除50个节点。 **取值范围**: UUID格式。 **默认取值**: 不涉及。
	NodeIds []string `json:"node_ids"`
}

func (o BatchDeleteNodesRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteNodesRequestBody struct{}"
	}

	return strings.Join([]string{"BatchDeleteNodesRequestBody", string(data)}, " ")
}
