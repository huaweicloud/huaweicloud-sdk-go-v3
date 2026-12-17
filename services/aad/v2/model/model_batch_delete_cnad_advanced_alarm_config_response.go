package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeleteCnadAdvancedAlarmConfigResponse Response Object
type BatchDeleteCnadAdvancedAlarmConfigResponse struct {

	// 删除成功的告警配置id
	SucceedAlarmIds *[]string `json:"succeed_alarm_ids,omitempty"`
	HttpStatusCode  int       `json:"-"`
}

func (o BatchDeleteCnadAdvancedAlarmConfigResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteCnadAdvancedAlarmConfigResponse struct{}"
	}

	return strings.Join([]string{"BatchDeleteCnadAdvancedAlarmConfigResponse", string(data)}, " ")
}
