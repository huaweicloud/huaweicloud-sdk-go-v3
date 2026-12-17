package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ClickHouseShardInfoBody ClickHouse 分片节点信息响应体。
type ClickHouseShardInfoBody struct {

	// **参数解释**：分片第一个节点的 IP。 **约束限制**：不涉及。 **取值范围**：IPv4 点分十进制地址。 **默认取值**：不涉及。
	FirstNodeIp string `json:"first_node_ip"`

	// **参数解释**：分片第一个节点的节点名。 **约束限制**：不涉及。 **取值范围**：长度 1-255 个字符。 **默认取值**：不涉及。
	FirstNodeName string `json:"first_node_name"`

	// **参数解释**：分片第一个节点的实例ID。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
	FirstNodeId string `json:"first_node_id"`

	// **参数解释**：分片第二个节点的 IP。 **约束限制**：不涉及。 **取值范围**：IPv4 点分十进制地址。 **默认取值**：不涉及，单副本部署不返回。
	SecondNodeIp *string `json:"second_node_ip,omitempty"`

	// **参数解释**：分片第二个节点的节点名。 **约束限制**：不涉及。 **取值范围**：长度 1-255 个字符。 **默认取值**：不涉及，单副本部署不返回。
	SecondNodeName *string `json:"second_node_name,omitempty"`

	// **参数解释**：分片第二个节点的实例ID。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及，单副本部署不返回。
	SecondNodeId *string `json:"second_node_id,omitempty"`

	// **参数解释**：最近一次缩容的状态。 **约束限制**：不涉及。 **取值范围**：100（缩容中）、150（等待校验）、200（缩容成功）、300（缩容失败）。 **默认取值**：不涉及，无缩容记录时为空串。
	LastDecommissedStatus *string `json:"last_decommissed_status,omitempty"`

	// **参数解释**：该分片节点是否参与最近一次缩容。 **约束限制**：不涉及。 **取值范围**：true、false。 **默认取值**：false。
	IsLastDecommissed *bool `json:"is_last_decommissed,omitempty"`

	// **参数解释**：该分片节点是否为缩容的目标节点。 **约束限制**：不涉及。 **取值范围**：true、false。 **默认取值**：false。
	IsTargetNode *bool `json:"is_target_node,omitempty"`
}

func (o ClickHouseShardInfoBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ClickHouseShardInfoBody struct{}"
	}

	return strings.Join([]string{"ClickHouseShardInfoBody", string(data)}, " ")
}
