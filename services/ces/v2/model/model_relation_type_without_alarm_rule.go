package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// RelationTypeWithoutAlarmRule **参数解释**： 屏蔽告警通知的实现方式。 **约束限制**： 不涉及。 **取值范围**： - RESOURCE：通过资源屏蔽告警通知。 - RESOURCE_POLICY_NOTIFICATION：通过告警策略屏蔽告警通知。 - RESOURCE_POLICY_ALARM：（**已废弃**，不推荐使用）通过屏蔽告警计算来屏蔽告警通知。 - EVENT.SYS: 通过事件来屏蔽告警 **默认取值**： 不涉及。
type RelationTypeWithoutAlarmRule struct {
	value string
}

type RelationTypeWithoutAlarmRuleEnum struct {
	RESOURCE                     RelationTypeWithoutAlarmRule
	RESOURCE_POLICY_NOTIFICATION RelationTypeWithoutAlarmRule
	RESOURCE_POLICY_ALARM        RelationTypeWithoutAlarmRule
	EVENT_SYS                    RelationTypeWithoutAlarmRule
}

func GetRelationTypeWithoutAlarmRuleEnum() RelationTypeWithoutAlarmRuleEnum {
	return RelationTypeWithoutAlarmRuleEnum{
		RESOURCE: RelationTypeWithoutAlarmRule{
			value: "RESOURCE",
		},
		RESOURCE_POLICY_NOTIFICATION: RelationTypeWithoutAlarmRule{
			value: "RESOURCE_POLICY_NOTIFICATION",
		},
		RESOURCE_POLICY_ALARM: RelationTypeWithoutAlarmRule{
			value: "RESOURCE_POLICY_ALARM",
		},
		EVENT_SYS: RelationTypeWithoutAlarmRule{
			value: "EVENT.SYS",
		},
	}
}

func (c RelationTypeWithoutAlarmRule) Value() string {
	return c.value
}

func (c RelationTypeWithoutAlarmRule) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *RelationTypeWithoutAlarmRule) UnmarshalJSON(b []byte) error {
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
