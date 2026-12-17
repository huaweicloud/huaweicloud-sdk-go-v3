package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type PutAlarmNotificationReq struct {

	// **参数解释**： 是否开启告警通知。   **约束限制**： 若notification_enabled为true，对应的alarm_notifications、ok_notifications至少有一个不能为空。若notification_enabled为false，对应的alarm_notifications、ok_notifications都为空。  **取值范围**： - true：开启。 - false：关闭。 **默认取值**： true
	NotificationEnabled bool `json:"notification_enabled"`

	// **参数解释**： 触发告警时，联系组/主题订阅的信息。 **约束限制**： 包含的通知信息的数量最多为10个，最少为0个，当notification_enabled字段为true时，该字段和ok_notifications至少其中一个字段不为0个。
	AlarmNotifications *[]Notification `json:"alarm_notifications,omitempty"`

	// **参数解释**： 告警恢复时，联系组/主题订阅的信息。 **约束限制**： 包含的通知信息的数量最多为10个，最少为0个，当notification_enabled字段为true时，该字段和alarm_notifications至少其中一个字段不为0个。
	OkNotifications *[]Notification `json:"ok_notifications,omitempty"`

	// **参数解释**： 告警通知开启时间，如：00:00。 **约束限制**： 当notification_enabled字段为true时，该字段必填。 **取值范围**： 只能包含数字、“:”，长度为1到64个字符。           **默认取值**： 不涉及。
	NotificationBeginTime *string `json:"notification_begin_time,omitempty"`

	// **参数解释**： 告警通知关闭时间。如 08:00  **约束限制**： 当notification_enabled字段为true时，该字段必填。 **取值范围**： 只能包含数字、“:”，长度为1到64个字符。           **默认取值**： 不涉及。
	NotificationEndTime *string `json:"notification_end_time,omitempty"`

	// **参数解释**： 时区，形如：\"GMT-08:00\"、\"GMT+08:00\"、\"GMT+0:00\"。    **约束限制**： 不涉及。 **取值范围**： 长度为1到16个字符。           **默认取值**： 不涉及。
	EffectiveTimezone *string `json:"effective_timezone,omitempty"`
}

func (o PutAlarmNotificationReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "PutAlarmNotificationReq struct{}"
	}

	return strings.Join([]string{"PutAlarmNotificationReq", string(data)}, " ")
}
