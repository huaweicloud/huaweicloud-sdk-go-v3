package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// AlarmPolicyIdResp **参数解释**： 告警策略ID。 **取值范围**： 长度为1到64个字符，只能包含字母、数字、-。
type AlarmPolicyIdResp struct {
}

func (o AlarmPolicyIdResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AlarmPolicyIdResp struct{}"
	}

	return strings.Join([]string{"AlarmPolicyIdResp", string(data)}, " ")
}
