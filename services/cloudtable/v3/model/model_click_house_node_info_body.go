package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ClickHouseNodeInfoBody **参数解释**：ClickHouse 逻辑集群节点信息响应体。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type ClickHouseNodeInfoBody struct {

	// **参数解释**：ClickHouse逻辑集群名称。 **取值范围**：不涉及
	VClusterName string `json:"v_cluster_name"`

	// **参数解释**：该逻辑集群下的分片节点列表。 **取值范围**：不涉及
	NodeList []ClickHouseShardInfoBody `json:"node_list"`
}

func (o ClickHouseNodeInfoBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ClickHouseNodeInfoBody struct{}"
	}

	return strings.Join([]string{"ClickHouseNodeInfoBody", string(data)}, " ")
}
