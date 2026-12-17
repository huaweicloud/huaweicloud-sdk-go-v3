package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateCnadAdvancedAlarmConfigResponse Response Object
type UpdateCnadAdvancedAlarmConfigResponse struct {

	// id
	AlarmId *string `json:"alarm_id,omitempty"`

	// 告警通知配置名称
	Name *string `json:"name,omitempty"`

	// 告警通知配置是否开启
	IsEnabled *bool `json:"is_enabled,omitempty"`

	// topic
	TopicUrn *string `json:"topic_urn,omitempty"`

	// 企业项目id
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`

	// 更新时间，13位毫秒级时间戳
	UpdateTime *int64 `json:"update_time,omitempty"`

	// ddos攻击事件是否通知
	IsNotifyDdos *bool `json:"is_notify_ddos,omitempty"`

	// 黑洞事件是否通知
	IsNotifyBlackhole *bool `json:"is_notify_blackhole,omitempty"`
	HttpStatusCode    int   `json:"-"`
}

func (o UpdateCnadAdvancedAlarmConfigResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateCnadAdvancedAlarmConfigResponse struct{}"
	}

	return strings.Join([]string{"UpdateCnadAdvancedAlarmConfigResponse", string(data)}, " ")
}
