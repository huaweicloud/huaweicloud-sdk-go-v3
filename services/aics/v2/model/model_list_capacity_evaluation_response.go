package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListCapacityEvaluationResponse Response Object
type ListCapacityEvaluationResponse struct {

	// **参数解释**: 容量评估列表。 **取值范围**: 不涉及。
	CapacityEvaluations *[]CapacityEvaluation `json:"capacity_evaluations,omitempty"`

	PageInfo       *PageInfo `json:"page_info,omitempty"`
	HttpStatusCode int       `json:"-"`
}

func (o ListCapacityEvaluationResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListCapacityEvaluationResponse struct{}"
	}

	return strings.Join([]string{"ListCapacityEvaluationResponse", string(data)}, " ")
}
