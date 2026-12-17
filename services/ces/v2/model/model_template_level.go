package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// TemplateLevel **参数解释**： 模板级别 **取值范围**： 枚举值，为空时代表非优选 - PREFERRED：优选
type TemplateLevel struct {
	value string
}

type TemplateLevelEnum struct {
	PREFERRED TemplateLevel
}

func GetTemplateLevelEnum() TemplateLevelEnum {
	return TemplateLevelEnum{
		PREFERRED: TemplateLevel{
			value: "PREFERRED",
		},
	}
}

func (c TemplateLevel) Value() string {
	return c.value
}

func (c TemplateLevel) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *TemplateLevel) UnmarshalJSON(b []byte) error {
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
