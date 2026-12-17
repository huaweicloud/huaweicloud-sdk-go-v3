package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NotificationPolicyId **参数解释**： 通知策略ID。 **约束限制**： 不涉及 **取值范围**： 长度为1到64的字符串。 **默认取值**： 不涉及
type NotificationPolicyId struct {
}

func (o NotificationPolicyId) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NotificationPolicyId struct{}"
	}

	return strings.Join([]string{"NotificationPolicyId", string(data)}, " ")
}
