package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteFrequencyControlRuleRequest Request Object
type DeleteFrequencyControlRuleRequest struct {

	// 规则id。
	PolicyId string `json:"policy_id"`

	// 域名。
	DomainName string `json:"domain_name"`

	// 实例类型。 - 0：大陆。 - 1：海外。
	OverseasType *string `json:"overseas_type,omitempty"`
}

func (o DeleteFrequencyControlRuleRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteFrequencyControlRuleRequest struct{}"
	}

	return strings.Join([]string{"DeleteFrequencyControlRuleRequest", string(data)}, " ")
}
