package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// AlarmLevelResp **参数解释**： 告警级别。 **取值范围**： - 1为紧急 - 2为重要 - 3为次要 - 4为提示
type AlarmLevelResp struct {
}

func (o AlarmLevelResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AlarmLevelResp struct{}"
	}

	return strings.Join([]string{"AlarmLevelResp", string(data)}, " ")
}
