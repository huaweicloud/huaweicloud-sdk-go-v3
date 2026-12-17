package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// OneClickAlarmEnabledResp **参数解释**： 是否启用一键告警。 **取值范围**： - true：开启 - false：关闭
type OneClickAlarmEnabledResp struct {
}

func (o OneClickAlarmEnabledResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "OneClickAlarmEnabledResp struct{}"
	}

	return strings.Join([]string{"OneClickAlarmEnabledResp", string(data)}, " ")
}
