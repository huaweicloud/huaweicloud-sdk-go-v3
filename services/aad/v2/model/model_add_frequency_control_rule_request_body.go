package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type AddFrequencyControlRuleRequestBody struct {

	// 规则名称。只能由中文、字母、数字、下划线、连字符、冒号和英文句号组成，且不能超过128个字符长度。
	Name string `json:"name"`

	// 限速频率，单位为次，范围为1~2147483647（即2^31-1）。
	LimitNum int32 `json:"limit_num"`

	// 限速周期，单位为秒，范围1~3600。
	LimitPeriod int32 `json:"limit_period"`

	// 阻断时长，单位为秒，范围0~65535。仅防护动作为阻断（BLOCK）时生效。
	LockTime *int32 `json:"lock_time,omitempty"`

	// 限速模式：源限速、目的限速。 源限速： - ip：IP限速，根据IP区分单个Web访问者。 - cookie：用户限速，根据Cookie键值区分单个Web访问者。 - header：用户限速，根据Header区分单个Web访问者。 - other：根据Referer（自定义请求访问的来源）字段区分单个Web访问者。  目的限速： - policy：策略限速。 - domain：域名限速。 - url：url限速。
	TagType string `json:"tag_type"`

	// 用户标识，当限速模式为用户限速（cookie或header）时，需要传该参数。只能由字母、数字、下划线、连字符和英文句号组成，且不能超过2048个字符长度。 选择cookie时，设置cookie字段名，即用户需要根据网站实际情况配置唯一可识别Web访问者的cookie中的某属性变量名。用户标识的cookie，不支持正则，必须完全匹配。例如：如果网站使用cookie中的某个字段name唯一标识用户，那么可以选取name字段来区分Web访问者。 选择header时，设置需要防护的自定义HTTP首部，即用户需要根据网站实际情况配置可识别Web访问者的HTTP首部。
	TagIndex *string `json:"tag_index,omitempty"`

	TagCondition *TagCondition `json:"tag_condition,omitempty"`

	Action *ActionInfo `json:"action"`

	// 限速条件。
	Conditions []FrequencyControlCondition `json:"conditions"`

	// 放行频率，单位为次，范围为0~limit_num值，周期同限速周期。当防护动作类型为dynamic_block（动态阻断）时，传该字段必填数。
	UnlockNum *int32 `json:"unlock_num,omitempty"`

	// 域名聚合统计。不支持策略限速。默认关闭。 - true：开启。 - false：关闭。
	DomainAggregation *bool `json:"domain_aggregation,omitempty"`

	// 全局计数。仅支持源限速，默认关闭。目的限速模式下默认开启。 - true：开启。 - false：关闭。
	RegionAggregation *bool `json:"region_aggregation,omitempty"`

	// 锁定验证。防护动作为人机验证时，可设置锁定验证时间。当人机验证未通过，在设定时间内的访问都要进行验证。 输入值必须在0到3600之间，当值大于0时，不能小于limit_period限速周期。
	CaptchaLockTime *int32 `json:"captcha_lock_time,omitempty"`
}

func (o AddFrequencyControlRuleRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AddFrequencyControlRuleRequestBody struct{}"
	}

	return strings.Join([]string{"AddFrequencyControlRuleRequestBody", string(data)}, " ")
}
