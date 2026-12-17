package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type UpdateNotificationPolicyConfigRequestBody struct {

	// **参数解释**： 是否开启告警通知。 **约束限制**： 不涉及 **取值范围**： - true：开启 - false：关闭 **默认取值**： 不涉及
	AlarmActionEnabled bool `json:"alarm_action_enabled"`

	// **参数解释**： 通知策略ID列表。 **约束限制**： 通知策略ID不能超过20个。
	NotificationPolicyIds []string `json:"notification_policy_ids"`
}

func (o UpdateNotificationPolicyConfigRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateNotificationPolicyConfigRequestBody struct{}"
	}

	return strings.Join([]string{"UpdateNotificationPolicyConfigRequestBody", string(data)}, " ")
}
