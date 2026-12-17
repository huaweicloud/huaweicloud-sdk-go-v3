package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type FrequencyControlRule struct {

	// id
	Id *string `json:"id,omitempty"`

	// 规则名称。
	Name *string `json:"name,omitempty"`

	// 限制频率。
	LimitNum *int32 `json:"limit_num,omitempty"`

	// 限速周期。
	LimitPeriod *int32 `json:"limit_period,omitempty"`

	// 阻断时长。
	LockTime *int32 `json:"lock_time,omitempty"`

	// 限速模式：源限速、目的限速。 源限速： - ip：IP限速，根据IP区分单个Web访问者。 - cookie：用户限速，根据Cookie键值区分单个Web访问者。 - header：用户限速，根据Header区分单个Web访问者。 - other：根据Referer（自定义请求访问的来源）字段区分单个Web访问者。  目的限速： - policy：策略限速。 - domain：域名限速。 - url：url限速。
	TagType *string `json:"tag_type,omitempty"`

	// 用户标识，当限速模式为用户限速（cookie或header）时。 选择cookie时，为cookie字段名。 选择header时，为需要防护的自定义HTTP首部。
	TagIndex *string `json:"tag_index,omitempty"`

	TagCondition *TagCondition `json:"tag_condition,omitempty"`

	Action *ActionInfo `json:"action,omitempty"`

	// 限速条件。
	Conditions *[]FrequencyControlCondition `json:"conditions,omitempty"`

	// 放行频率。
	UnlockNum *int32 `json:"unlock_num,omitempty"`

	// 域名聚合统计。
	DomainAggregation *bool `json:"domain_aggregation,omitempty"`

	// 全局计数。
	RegionAggregation *bool `json:"region_aggregation,omitempty"`

	// 锁定验证。
	CaptchaLockTime *int32 `json:"captcha_lock_time,omitempty"`

	// 是否灰度生效。 - false：立即生效。
	GrayscaleTime *bool `json:"grayscale_time,omitempty"`
}

func (o FrequencyControlRule) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "FrequencyControlRule struct{}"
	}

	return strings.Join([]string{"FrequencyControlRule", string(data)}, " ")
}
