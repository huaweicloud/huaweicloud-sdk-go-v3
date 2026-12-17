package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListNotificationPolicyConfigResponse Response Object
type ListNotificationPolicyConfigResponse struct {

	// **参数解释**： 是否开启告警通知。 **取值范围**： - true：开启 - false：关闭
	AlarmActionEnabled *bool `json:"alarm_action_enabled,omitempty"`

	// **参数解释**： 关联的通知策略ID列表。
	NotificationPolicyIds *[]string `json:"notification_policy_ids,omitempty"`
	HttpStatusCode        int       `json:"-"`
}

func (o ListNotificationPolicyConfigResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListNotificationPolicyConfigResponse struct{}"
	}

	return strings.Join([]string{"ListNotificationPolicyConfigResponse", string(data)}, " ")
}
