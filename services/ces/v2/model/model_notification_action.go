package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// NotificationAction 通知目标
type NotificationAction struct {

	// **参数解释**： 通知终端类型。 **约束限制**： 不涉及。 **取值范围**： 枚举值。 - notification：SMN - contact：联系人 **默认取值**： 不涉及。
	Type NotificationActionType `json:"type"`

	// **参数解释**： 通知终端列表。 **约束限制**： 通知终端列表个数为1到20。
	NotificationList []string `json:"notification_list"`
}

func (o NotificationAction) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NotificationAction struct{}"
	}

	return strings.Join([]string{"NotificationAction", string(data)}, " ")
}

type NotificationActionType struct {
	value string
}

type NotificationActionTypeEnum struct {
	NOTIFICATION NotificationActionType
	CONTACT      NotificationActionType
}

func GetNotificationActionTypeEnum() NotificationActionTypeEnum {
	return NotificationActionTypeEnum{
		NOTIFICATION: NotificationActionType{
			value: "notification",
		},
		CONTACT: NotificationActionType{
			value: "contact",
		},
	}
}

func (c NotificationActionType) Value() string {
	return c.value
}

func (c NotificationActionType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *NotificationActionType) UnmarshalJSON(b []byte) error {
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
