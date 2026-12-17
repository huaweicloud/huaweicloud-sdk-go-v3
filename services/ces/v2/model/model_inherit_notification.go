package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// InheritNotification **参数解释**： 告警规则的通知是否继承资源分组的通知配置。 **约束限制**： 不涉及 **取值范围**： - inherit: 继承。关联创建的告警规则会继承资源分组的通知配置。 - no_inherit: 不继承。关联创建的告警规则不会继承资源分组的通知配置。 **默认取值**： 不涉及
type InheritNotification struct {
	value string
}

type InheritNotificationEnum struct {
	INHERIT    InheritNotification
	NO_INHERIT InheritNotification
}

func GetInheritNotificationEnum() InheritNotificationEnum {
	return InheritNotificationEnum{
		INHERIT: InheritNotification{
			value: "inherit",
		},
		NO_INHERIT: InheritNotification{
			value: "no_inherit",
		},
	}
}

func (c InheritNotification) Value() string {
	return c.value
}

func (c InheritNotification) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *InheritNotification) UnmarshalJSON(b []byte) error {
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
