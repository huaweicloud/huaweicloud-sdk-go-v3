package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateAdvancedAlarmConfigRequestBody 创建高级告警通知配置信息
type CreateAdvancedAlarmConfigRequestBody struct {

	// 是否开启，默认开启
	IsEnabled *bool `json:"is_enabled,omitempty"`

	// 企业项目id
	EnterpriseProjectId string `json:"enterprise_project_id"`

	// 告警通知配置名称，只能由数字、字母、中划线、下划线和英文句点组成,且不能超过64个字符长度。
	Name string `json:"name"`

	// topic
	TopicUrn string `json:"topic_urn"`

	// ddos攻击事件是否通知
	IsNotifyDdos bool `json:"is_notify_ddos"`

	// 黑洞事件是否通知
	IsNotifyBlackhole bool `json:"is_notify_blackhole"`
}

func (o CreateAdvancedAlarmConfigRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateAdvancedAlarmConfigRequestBody struct{}"
	}

	return strings.Join([]string{"CreateAdvancedAlarmConfigRequestBody", string(data)}, " ")
}
