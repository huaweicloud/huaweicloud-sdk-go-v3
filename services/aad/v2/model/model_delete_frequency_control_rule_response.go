package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteFrequencyControlRuleResponse Response Object
type DeleteFrequencyControlRuleResponse struct {
	Body           *interface{} `json:"body,omitempty"`
	HttpStatusCode int          `json:"-"`
}

func (o DeleteFrequencyControlRuleResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteFrequencyControlRuleResponse struct{}"
	}

	return strings.Join([]string{"DeleteFrequencyControlRuleResponse", string(data)}, " ")
}
