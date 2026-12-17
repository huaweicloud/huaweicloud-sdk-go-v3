package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeleteAdvancedAlarmConfigResponse Response Object
type BatchDeleteAdvancedAlarmConfigResponse struct {

	// 删除成功的告警配置id
	SucceedAlarmIds *[]string `json:"succeed_alarm_ids,omitempty"`
	HttpStatusCode  int       `json:"-"`
}

func (o BatchDeleteAdvancedAlarmConfigResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteAdvancedAlarmConfigResponse struct{}"
	}

	return strings.Join([]string{"BatchDeleteAdvancedAlarmConfigResponse", string(data)}, " ")
}
