package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// AlarmDescriptionResp **参数解释**： 告警规则描述信息。     **取值范围**： 长度为0到256个字符。
type AlarmDescriptionResp struct {
}

func (o AlarmDescriptionResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AlarmDescriptionResp struct{}"
	}

	return strings.Join([]string{"AlarmDescriptionResp", string(data)}, " ")
}
