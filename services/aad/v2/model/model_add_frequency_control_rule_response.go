package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// AddFrequencyControlRuleResponse Response Object
type AddFrequencyControlRuleResponse struct {

	// 规则名称。
	Name *string `json:"name,omitempty"`

	// 限速频率。
	LimitNum *string `json:"limit_num,omitempty"`

	// 限速周期。
	LimitPeriod *string `json:"limit_period,omitempty"`

	// 阻断时长。
	LockTime *string `json:"lock_time,omitempty"`

	// 限速模式。
	TagType *string `json:"tag_type,omitempty"`

	// 用户标识。
	TagIndex *string `json:"tag_index,omitempty"`

	Action *ActionInfo `json:"action,omitempty"`

	TagCondition *TagCondition `json:"tag_condition,omitempty"`

	// 规则ID。
	Id *string `json:"id,omitempty"`

	// 限速条件。
	Conditions *[]FrequencyControlCondition `json:"conditions,omitempty"`

	// 域名聚合统计。
	DomainAggregation *bool `json:"domain_aggregation,omitempty"`

	// 全局计数。
	RegionAggregation *bool `json:"region_aggregation,omitempty"`

	// 锁定验证。
	CaptchaLockTime *int32 `json:"captcha_lock_time,omitempty"`

	// 生效时间，是否灰度生效。 - false：立即生效。
	GrayscaleTime  *bool `json:"grayscale_time,omitempty"`
	HttpStatusCode int   `json:"-"`
}

func (o AddFrequencyControlRuleResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AddFrequencyControlRuleResponse struct{}"
	}

	return strings.Join([]string{"AddFrequencyControlRuleResponse", string(data)}, " ")
}
