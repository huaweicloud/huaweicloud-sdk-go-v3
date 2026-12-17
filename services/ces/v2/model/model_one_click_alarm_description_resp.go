package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// OneClickAlarmDescriptionResp **参数解释**： 一键告警的描述信息。 **取值范围**： 字符长度在0到256之间。
type OneClickAlarmDescriptionResp struct {
}

func (o OneClickAlarmDescriptionResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "OneClickAlarmDescriptionResp struct{}"
	}

	return strings.Join([]string{"OneClickAlarmDescriptionResp", string(data)}, " ")
}
