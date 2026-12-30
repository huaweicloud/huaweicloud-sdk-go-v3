package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ClickHouseShardInfoBody **参数解释**：ClickHouse 分片节点信息响应体。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type ClickHouseShardInfoBody struct {

	// **参数解释**：分片第一个节点的IP。 **取值范围**：IPv4点分十进制地址。
	FirstNodeIp string `json:"first_node_ip"`

	// **参数解释**：分片第一个节点的节点名。 **取值范围**：不涉及
	FirstNodeName string `json:"first_node_name"`

	// **参数解释**：分片第一个节点的实例ID。 **取值范围**：不涉及
	FirstNodeId string `json:"first_node_id"`

	// **参数解释**：分片第二个节点的IP。 **取值范围**：IPv4点分十进制地址。
	SecondNodeIp *string `json:"second_node_ip,omitempty"`

	// **参数解释**：分片第二个节点的节点名。 **取值范围**：不涉及
	SecondNodeName *string `json:"second_node_name,omitempty"`

	// **参数解释**：分片第二个节点的实例ID。 **取值范围**：不涉及
	SecondNodeId *string `json:"second_node_id,omitempty"`

	// **参数解释**：最近一次缩容的状态。 **取值范围**：100：缩容中150：等待校验200：缩容成功300：缩容失败
	LastDecommissedStatus *string `json:"last_decommissed_status,omitempty"`

	// **参数解释**：该分片节点是否参与最近一次缩容。 **取值范围**： - true：参与最近一次缩容 - false：未参与最近一次缩容
	IsLastDecommissed *bool `json:"is_last_decommissed,omitempty"`

	// **参数解释**：该分片节点是否为缩容的目标节点。 **取值范围**： - true：缩容的目标节点 - false：非缩容的目标节点
	IsTargetNode *bool `json:"is_target_node,omitempty"`
}

func (o ClickHouseShardInfoBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ClickHouseShardInfoBody struct{}"
	}

	return strings.Join([]string{"ClickHouseShardInfoBody", string(data)}, " ")
}
