package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// AlarmConfigItem 告警通知配置信息
type AlarmConfigItem struct {

	// id
	AlarmId string `json:"alarm_id"`

	// 告警通知配置名称
	Name string `json:"name"`

	// 告警通知配置是否开启
	IsEnabled bool `json:"is_enabled"`

	// topic
	TopicUrn string `json:"topic_urn"`

	// 企业项目id
	EnterpriseProjectId string `json:"enterprise_project_id"`

	// 更新时间，13位毫秒级时间戳
	UpdateTime int64 `json:"update_time"`

	// ddos攻击事件是否通知
	IsNotifyDdos bool `json:"is_notify_ddos"`

	// 黑洞事件是否通知
	IsNotifyBlackhole bool `json:"is_notify_blackhole"`
}

func (o AlarmConfigItem) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AlarmConfigItem struct{}"
	}

	return strings.Join([]string{"AlarmConfigItem", string(data)}, " ")
}
