package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateFrequencyControlRuleResponse Response Object
type UpdateFrequencyControlRuleResponse struct {
	Body           *interface{} `json:"body,omitempty"`
	HttpStatusCode int          `json:"-"`
}

func (o UpdateFrequencyControlRuleResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateFrequencyControlRuleResponse struct{}"
	}

	return strings.Join([]string{"UpdateFrequencyControlRuleResponse", string(data)}, " ")
}
