package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeleteAdvancedAlarmConfigRequestBody 待删告警通知配置id
type BatchDeleteAdvancedAlarmConfigRequestBody struct {

	// 待删告警通知配置id
	AlarmIds []string `json:"alarm_ids"`
}

func (o BatchDeleteAdvancedAlarmConfigRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteAdvancedAlarmConfigRequestBody struct{}"
	}

	return strings.Join([]string{"BatchDeleteAdvancedAlarmConfigRequestBody", string(data)}, " ")
}
