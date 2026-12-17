package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateAdvancedAlarmConfigRequest Request Object
type UpdateAdvancedAlarmConfigRequest struct {

	// 告警通知配置ID。
	AlarmId string `json:"alarm_id"`

	Body *UpdateAdvancedAlarmConfigRequestBody `json:"body,omitempty"`
}

func (o UpdateAdvancedAlarmConfigRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateAdvancedAlarmConfigRequest struct{}"
	}

	return strings.Join([]string{"UpdateAdvancedAlarmConfigRequest", string(data)}, " ")
}
