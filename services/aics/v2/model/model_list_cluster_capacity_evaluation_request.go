package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListClusterCapacityEvaluationRequest Request Object
type ListClusterCapacityEvaluationRequest struct {

	// **参数解释**: 分页标记，本次请求获取该标记后的资源，base64编码。 **约束限制**: 不涉及。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	Marker *string `json:"marker,omitempty"`

	// **参数解释**: 分页查询单页记录数量。 **约束限制**: 不涉及。 **取值范围**: 1-10。 **默认取值**: 10。
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**: 超节点规格列表，用于筛选指定规格的可售情况。可从查询超节点类型列表接口获取。 **约束限制**: 最多10个规格。与node_types互斥，两者只能传其中一个，不能同时传也不能都不传。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **默认取值**: 不涉及。
	HypernodeTypes *[]string `json:"hypernode_types,omitempty"`

	// **参数解释**: 节点规格列表，用于筛选指定规格的可售情况。 **约束限制**: 最多10个规格。与hypernode_types互斥，两者只能传其中一个，不能同时传也不能都不传。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **默认取值**: 不涉及。
	NodeTypes *[]string `json:"node_types,omitempty"`

	// **参数解释**: 集群ID，用于筛选指定集群的可售情况。可从查询集群列表接口获取。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	ClusterId string `json:"cluster_id"`
}

func (o ListClusterCapacityEvaluationRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListClusterCapacityEvaluationRequest struct{}"
	}

	return strings.Join([]string{"ListClusterCapacityEvaluationRequest", string(data)}, " ")
}
