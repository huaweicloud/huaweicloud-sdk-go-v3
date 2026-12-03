package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ArchEnum **参数解释**: CPU架构类型。 **取值范围**:  cpu架构类型枚举值：ARM。
type ArchEnum struct {
	value string
}

type ArchEnumEnum struct {
	ARM ArchEnum
}

func GetArchEnumEnum() ArchEnumEnum {
	return ArchEnumEnum{
		ARM: ArchEnum{
			value: "ARM",
		},
	}
}

func (c ArchEnum) Value() string {
	return c.value
}

func (c ArchEnum) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ArchEnum) UnmarshalJSON(b []byte) error {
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
