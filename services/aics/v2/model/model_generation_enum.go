package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// GenerationEnum **参数解释**: 规格代次，表示超节点、节点的芯片代次。 **取值范围**:  规格（芯片）代次枚举值：A5（Ascend5）。
type GenerationEnum struct {
	value string
}

type GenerationEnumEnum struct {
	A5 GenerationEnum
}

func GetGenerationEnumEnum() GenerationEnumEnum {
	return GenerationEnumEnum{
		A5: GenerationEnum{
			value: "A5",
		},
	}
}

func (c GenerationEnum) Value() string {
	return c.value
}

func (c GenerationEnum) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *GenerationEnum) UnmarshalJSON(b []byte) error {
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
