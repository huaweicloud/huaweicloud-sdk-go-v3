package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateOneClickAlarmResponse Response Object
type CreateOneClickAlarmResponse struct {

	// **参数解释**： 一键告警ID。 **取值范围**： 只能为字母或者数字，字符长度为1到64。
	OneClickAlarmId *string `json:"one_click_alarm_id,omitempty"`
	HttpStatusCode  int     `json:"-"`
}

func (o CreateOneClickAlarmResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateOneClickAlarmResponse struct{}"
	}

	return strings.Join([]string{"CreateOneClickAlarmResponse", string(data)}, " ")
}
