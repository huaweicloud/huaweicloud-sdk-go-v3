package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListClusterCapacityEvaluationResponse Response Object
type ListClusterCapacityEvaluationResponse struct {

	// **参数解释**: 集群容量评估列表。 **取值范围**: 不涉及。
	ClusterCapacityEvaluations *[]ClusterCapacityEvaluation `json:"cluster_capacity_evaluations,omitempty"`

	PageInfo       *PageInfo `json:"page_info,omitempty"`
	HttpStatusCode int       `json:"-"`
}

func (o ListClusterCapacityEvaluationResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListClusterCapacityEvaluationResponse struct{}"
	}

	return strings.Join([]string{"ListClusterCapacityEvaluationResponse", string(data)}, " ")
}
