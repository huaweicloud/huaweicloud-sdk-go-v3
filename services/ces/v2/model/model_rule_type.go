package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// RuleType **参数解释**： 告警类型。 **约束限制**： 不涉及。 **取值范围**： 枚举值。 - metric：指标。 - event：事件。 - availability：可用性。 - wan：广域网质量。 - website：站点监控。 **默认取值**： 不涉及。
type RuleType struct {
	value string
}

type RuleTypeEnum struct {
	METRIC       RuleType
	EVENT        RuleType
	AVAILABILITY RuleType
	WAN          RuleType
	WEBSITE      RuleType
}

func GetRuleTypeEnum() RuleTypeEnum {
	return RuleTypeEnum{
		METRIC: RuleType{
			value: "metric",
		},
		EVENT: RuleType{
			value: "event",
		},
		AVAILABILITY: RuleType{
			value: "availability",
		},
		WAN: RuleType{
			value: "wan",
		},
		WEBSITE: RuleType{
			value: "website",
		},
	}
}

func (c RuleType) Value() string {
	return c.value
}

func (c RuleType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *RuleType) UnmarshalJSON(b []byte) error {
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
