package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// RuleTypeResp **参数解释**： 告警类型。 **取值范围**： 枚举值。 - metric：指标。 - event：事件。 - availability：可用性。 - wan：广域网质量。 - website：站点监控。
type RuleTypeResp struct {
	value string
}

type RuleTypeRespEnum struct {
	METRIC       RuleTypeResp
	EVENT        RuleTypeResp
	AVAILABILITY RuleTypeResp
	WAN          RuleTypeResp
	WEBSITE      RuleTypeResp
}

func GetRuleTypeRespEnum() RuleTypeRespEnum {
	return RuleTypeRespEnum{
		METRIC: RuleTypeResp{
			value: "metric",
		},
		EVENT: RuleTypeResp{
			value: "event",
		},
		AVAILABILITY: RuleTypeResp{
			value: "availability",
		},
		WAN: RuleTypeResp{
			value: "wan",
		},
		WEBSITE: RuleTypeResp{
			value: "website",
		},
	}
}

func (c RuleTypeResp) Value() string {
	return c.value
}

func (c RuleTypeResp) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *RuleTypeResp) UnmarshalJSON(b []byte) error {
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
