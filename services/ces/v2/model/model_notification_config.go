package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

type NotificationConfig struct {

	// **参数解释**： 通知支持的动作类型配置（alarm：触发，ok：恢复）。 **约束限制**： 列表元素取值只能是alarm和ok。 **取值范围**： 列表长度为1到2。 **默认取值**： 不涉及。
	NotificationActionTypes *[]NotificationConfigNotificationActionTypes `json:"notification_action_types,omitempty"`

	// **参数解释**： 通知生效开始时间。 **约束限制**： 必须为时间值格式（00:00-23:59）。 **取值范围**： 时间范围为00:00到23:59。 **默认取值**： 不涉及。
	ValidateStartTime *string `json:"validate_start_time,omitempty"`

	// **参数解释**： 通知生效截止时间。 **约束限制**： 必须为时间值格式（00:00-23:59）。 **取值范围**： 时间范围为00:00到23:59。 **默认取值**： 不涉及。
	ValidateEndTime *string `json:"validate_end_time,omitempty"`

	// **参数解释**： 生效时间时区定义。 **约束限制**： 必须为时区格式。 **取值范围**： 不涉及。 **默认取值**： 不涉及。
	EffectiveTimezone *string `json:"effective_timezone,omitempty"`

	// **参数解释**： 通知终端列表。 **约束限制**： 不涉及。 **取值范围**： 列表对象数量为1到20。 **默认取值**： 不涉及。
	NotificationActions *[]NotificationAction `json:"notification_actions,omitempty"`

	NotificationTemplateInfo *NotificationTemplateInfo `json:"notification_template_info,omitempty"`
}

func (o NotificationConfig) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NotificationConfig struct{}"
	}

	return strings.Join([]string{"NotificationConfig", string(data)}, " ")
}

type NotificationConfigNotificationActionTypes struct {
	value string
}

type NotificationConfigNotificationActionTypesEnum struct {
	ALARM NotificationConfigNotificationActionTypes
	OK    NotificationConfigNotificationActionTypes
}

func GetNotificationConfigNotificationActionTypesEnum() NotificationConfigNotificationActionTypesEnum {
	return NotificationConfigNotificationActionTypesEnum{
		ALARM: NotificationConfigNotificationActionTypes{
			value: "alarm",
		},
		OK: NotificationConfigNotificationActionTypes{
			value: "ok",
		},
	}
}

func (c NotificationConfigNotificationActionTypes) Value() string {
	return c.value
}

func (c NotificationConfigNotificationActionTypes) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *NotificationConfigNotificationActionTypes) UnmarshalJSON(b []byte) error {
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
