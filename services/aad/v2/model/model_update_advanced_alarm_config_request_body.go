package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateAdvancedAlarmConfigRequestBody 更新告警通知配置
type UpdateAdvancedAlarmConfigRequestBody struct {

	// 告警通知配置是否开启
	IsEnabled *bool `json:"is_enabled,omitempty"`

	// 告警通知配置名称
	Name *string `json:"name,omitempty"`

	// topic
	TopicUrn *string `json:"topic_urn,omitempty"`

	// ddos攻击事件是否通知
	IsNotifyDdos *bool `json:"is_notify_ddos,omitempty"`

	// 黑洞事件是否通知
	IsNotifyBlackhole *bool `json:"is_notify_blackhole,omitempty"`
}

func (o UpdateAdvancedAlarmConfigRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateAdvancedAlarmConfigRequestBody struct{}"
	}

	return strings.Join([]string{"UpdateAdvancedAlarmConfigRequestBody", string(data)}, " ")
}
