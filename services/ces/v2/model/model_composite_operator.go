package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// CompositeOperator **参数解释**： 复合运算符。 **取值范围**: 当字段为空时，取值为**DEFAULT*** 枚举值： - AND：“与”运算。满足“全部”策略则发送告警。 - DEFAULT：“默认”运算。满足“任意”策略则发送告警。 - OR: 【已废弃】“或”运算。
type CompositeOperator struct {
	value string
}

type CompositeOperatorEnum struct {
	OR      CompositeOperator
	AND     CompositeOperator
	DEFAULT CompositeOperator
}

func GetCompositeOperatorEnum() CompositeOperatorEnum {
	return CompositeOperatorEnum{
		OR: CompositeOperator{
			value: "OR",
		},
		AND: CompositeOperator{
			value: "AND",
		},
		DEFAULT: CompositeOperator{
			value: "DEFAULT",
		},
	}
}

func (c CompositeOperator) Value() string {
	return c.value
}

func (c CompositeOperator) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CompositeOperator) UnmarshalJSON(b []byte) error {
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
