package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ClusterStatistics **参数解释**: 集群下的资源统计信息。 **约束限制**: 不涉及。
type ClusterStatistics struct {

	// **参数解释**: 集群唯一标识UUID。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	ClusterId *string `json:"cluster_id,omitempty"`

	// **参数解释**: 集群下的超节点数量。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	HypernodeCount *int32 `json:"hypernode_count,omitempty"`

	// **参数解释**: 集群下超节点包含的子节点数量。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	HypernodeNodeCount *int32 `json:"hypernode_node_count,omitempty"`

	// **参数解释**: 集群下超节点包含的故障子节点数量。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	FaultyHypernodeNodeCount *int32 `json:"faulty_hypernode_node_count,omitempty"`

	// **参数解释**: 集群下的单计算节点数量。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	NodeCount *int32 `json:"node_count,omitempty"`

	// **参数解释**: 集群下的故障单计算节点数量。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	FaultyNodeCount *int32 `json:"faulty_node_count,omitempty"`
}

func (o ClusterStatistics) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ClusterStatistics struct{}"
	}

	return strings.Join([]string{"ClusterStatistics", string(data)}, " ")
}
