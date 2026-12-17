package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateFrequencyControlRuleRequest Request Object
type UpdateFrequencyControlRuleRequest struct {

	// 规则id。
	PolicyId string `json:"policy_id"`

	// 域名。
	DomainName string `json:"domain_name"`

	// 防护区域。 - 0：大陆。 - 1：海外。
	OverseasType int32 `json:"overseas_type"`

	Body *UpdateFrequencyControlRuleRequestBody `json:"body,omitempty"`
}

func (o UpdateFrequencyControlRuleRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateFrequencyControlRuleRequest struct{}"
	}

	return strings.Join([]string{"UpdateFrequencyControlRuleRequest", string(data)}, " ")
}
