package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateCnadAdvancedAlarmConfigRequest Request Object
type UpdateCnadAdvancedAlarmConfigRequest struct {

	// 告警配置id
	AlarmId string `json:"alarm_id"`

	Body *UpdateAdvancedAlarmConfigRequestBody `json:"body,omitempty"`
}

func (o UpdateCnadAdvancedAlarmConfigRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateCnadAdvancedAlarmConfigRequest struct{}"
	}

	return strings.Join([]string{"UpdateCnadAdvancedAlarmConfigRequest", string(data)}, " ")
}
