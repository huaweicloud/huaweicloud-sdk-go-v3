package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchEnableAlarmRulesResponse Response Object
type BatchEnableAlarmRulesResponse struct {

	// **参数解释**： 成功启停的告警规则ID列表。 告警规则ID格式限制：以al开头，只能由大写字母、小写字母、数字组成，长度为24个字符。
	AlarmIds       *[]string `json:"alarm_ids,omitempty"`
	HttpStatusCode int       `json:"-"`
}

func (o BatchEnableAlarmRulesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchEnableAlarmRulesResponse struct{}"
	}

	return strings.Join([]string{"BatchEnableAlarmRulesResponse", string(data)}, " ")
}
