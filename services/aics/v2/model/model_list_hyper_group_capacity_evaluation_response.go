package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListHyperGroupCapacityEvaluationResponse Response Object
type ListHyperGroupCapacityEvaluationResponse struct {

	// **参数解释**: 超节点组容量评估列表。 **取值范围**: 不涉及。
	HyperGroupCapacityEvaluations *[]HyperGroupCapacityEvaluation `json:"hyper_group_capacity_evaluations,omitempty"`

	PageInfo       *PageInfo `json:"page_info,omitempty"`
	HttpStatusCode int       `json:"-"`
}

func (o ListHyperGroupCapacityEvaluationResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListHyperGroupCapacityEvaluationResponse struct{}"
	}

	return strings.Join([]string{"ListHyperGroupCapacityEvaluationResponse", string(data)}, " ")
}
