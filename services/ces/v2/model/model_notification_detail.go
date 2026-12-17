package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// NotificationDetail **参数解释**： 资源分组的通知配置信息。 **约束限制**： 不涉及。
type NotificationDetail struct {

	// **参数解释**： 告警通知开关。 **约束限制**： 不涉及。 **取值范围**： - true：启用 - false：不启用 **默认取值**： 不涉及。
	NotificationEnabled bool `json:"notification_enabled"`

	// **参数解释**： 通知方式。 **约束限制**： 不涉及。 **取值范围**： - NOTIFICATION_POLICY：通知策略 - NOTIFICATION_GROUP：联系组 - TOPIC_SUBSCRIPTION：主题订阅 **默认取值**： 不涉及。
	NotificationManner *NotificationDetailNotificationManner `json:"notification_manner,omitempty"`

	// **参数解释**： 通知策略ID列表。 **约束限制**： 当通知方式为通知策略时（NOTIFICATION_POLICY），该字段不能为空。 **取值范围**： 列表长度为0到20。 **默认取值**： 不涉及。
	NotificationPolicyIds *[]string `json:"notification_policy_ids,omitempty"`

	NotificationGroupConfig *NotificationConfig `json:"notification_group_config,omitempty"`

	TopicSubscriptionConfig *NotificationConfig `json:"topic_subscription_config,omitempty"`
}

func (o NotificationDetail) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NotificationDetail struct{}"
	}

	return strings.Join([]string{"NotificationDetail", string(data)}, " ")
}

type NotificationDetailNotificationManner struct {
	value string
}

type NotificationDetailNotificationMannerEnum struct {
	NOTIFICATION_POLICY NotificationDetailNotificationManner
	NOTIFICATION_GROUP  NotificationDetailNotificationManner
	TOPIC_SUBSCRIPTION  NotificationDetailNotificationManner
}

func GetNotificationDetailNotificationMannerEnum() NotificationDetailNotificationMannerEnum {
	return NotificationDetailNotificationMannerEnum{
		NOTIFICATION_POLICY: NotificationDetailNotificationManner{
			value: "NOTIFICATION_POLICY",
		},
		NOTIFICATION_GROUP: NotificationDetailNotificationManner{
			value: "NOTIFICATION_GROUP",
		},
		TOPIC_SUBSCRIPTION: NotificationDetailNotificationManner{
			value: "TOPIC_SUBSCRIPTION",
		},
	}
}

func (c NotificationDetailNotificationManner) Value() string {
	return c.value
}

func (c NotificationDetailNotificationManner) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *NotificationDetailNotificationManner) UnmarshalJSON(b []byte) error {
	myConverter := converter.StringConverterFactory("string")
	if myConverter == nil {
		return errors.New("unsupported StringConverter type: string")
	}

	interf, err := myConverter.CovertStringToInterface(strings.Trim(string(b[:]), "\""))
	if err != nil {
		return err
	}

	if val, ok := interf.(string); ok {
		c.value = val
		return nil
	} else {
		return errors.New("convert enum data to string error")
	}
}
