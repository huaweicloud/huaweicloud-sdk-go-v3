package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowAutoEnlargePolicyResponse Response Object
type ShowAutoEnlargePolicyResponse struct {

	// 是否已开启自动扩容，true为开启
	SwitchOption *bool `json:"switch_option,omitempty"`

	// 扩容上限，单位GB
	LimitSize *int32 `json:"limit_size,omitempty"`

	// 可用空间百分比，小于等于此值或者10GB时触发扩容
	TriggerThreshold *int32 `json:"trigger_threshold,omitempty"`

	// 每次自动扩容的百分比步长，开启自定义步长功能时返回。
	StepPercent *int32 `json:"step_percent,omitempty"`

	// 备机磁盘使用率达到trigger_threshold字段配置的阈值时，是否触发实例扩容，仅RDS for MySQL的主备实例支持。
	ConsiderStandbyDisk *bool `json:"consider_standby_disk,omitempty"`
	HttpStatusCode      int   `json:"-"`
}

func (o ShowAutoEnlargePolicyResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowAutoEnlargePolicyResponse struct{}"
	}

	return strings.Join([]string{"ShowAutoEnlargePolicyResponse", string(data)}, " ")
}
