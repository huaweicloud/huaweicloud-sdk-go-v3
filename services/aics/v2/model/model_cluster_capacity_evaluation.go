package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ClusterCapacityEvaluation 集群容量评估记录
type ClusterCapacityEvaluation struct {

	// **参数解释**: 可用区ID。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	AvailabilityZoneId *string `json:"availability_zone_id,omitempty"`

	// **参数解释**: 超节点规格。可从查询超节点类型列表接口获取。传入hypernode_types时返回此字段，与node_type互斥。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	HypernodeType *string `json:"hypernode_type,omitempty"`

	// **参数解释**: 节点规格。传入node_types时返回此字段，与hypernode_type互斥。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	NodeType *string `json:"node_type,omitempty"`

	// **参数解释**: 集群ID。可从查询集群列表接口获取。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	ClusterId *string `json:"cluster_id,omitempty"`

	// **参数解释**: 是否可购买。 **取值范围**:  - true：可购买。 - false：已售罄。
	IsAvailable *bool `json:"is_available,omitempty"`
}

func (o ClusterCapacityEvaluation) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ClusterCapacityEvaluation struct{}"
	}

	return strings.Join([]string{"ClusterCapacityEvaluation", string(data)}, " ")
}
