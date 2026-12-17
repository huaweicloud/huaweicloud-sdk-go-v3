package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// FeatureSpec feature_map 中单个键的定义。
type FeatureSpec struct {

	// **参数解释**：feature_map 的键名。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
	FeatureKey string `json:"feature_key"`

	// **参数解释**：该键的必选性。 **约束限制**：不涉及。 **取值范围**：required（创建时必须传）、conditional（满足条件时必传）、optional（可选）。 **默认取值**：不涉及。
	Required FeatureSpecRequired `json:"required"`

	// **参数解释**：该键的取值类型。 **约束限制**：不涉及。 **取值范围**：enum（枚举）、boolean（布尔字符串）、string（自由字符串）、integer（整数字符串）。 **默认取值**：不涉及。
	ValueType FeatureSpecValueType `json:"value_type"`

	// **参数解释**：value_type 为 enum 或 boolean 时的全部可选值。 **约束限制**：不涉及。 **取值范围**：数组元素个数 0-32；value_type 为 string 或 integer 时返回空数组。 **默认取值**：不涉及。
	AllowedValues []string `json:"allowed_values"`
}

func (o FeatureSpec) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "FeatureSpec struct{}"
	}

	return strings.Join([]string{"FeatureSpec", string(data)}, " ")
}

type FeatureSpecRequired struct {
	value string
}

type FeatureSpecRequiredEnum struct {
	REQUIRED    FeatureSpecRequired
	CONDITIONAL FeatureSpecRequired
	OPTIONAL    FeatureSpecRequired
}

func GetFeatureSpecRequiredEnum() FeatureSpecRequiredEnum {
	return FeatureSpecRequiredEnum{
		REQUIRED: FeatureSpecRequired{
			value: "required",
		},
		CONDITIONAL: FeatureSpecRequired{
			value: "conditional",
		},
		OPTIONAL: FeatureSpecRequired{
			value: "optional",
		},
	}
}

func (c FeatureSpecRequired) Value() string {
	return c.value
}

func (c FeatureSpecRequired) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *FeatureSpecRequired) UnmarshalJSON(b []byte) error {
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

type FeatureSpecValueType struct {
	value string
}

type FeatureSpecValueTypeEnum struct {
	ENUM    FeatureSpecValueType
	BOOLEAN FeatureSpecValueType
	STRING  FeatureSpecValueType
	INTEGER FeatureSpecValueType
}

func GetFeatureSpecValueTypeEnum() FeatureSpecValueTypeEnum {
	return FeatureSpecValueTypeEnum{
		ENUM: FeatureSpecValueType{
			value: "enum",
		},
		BOOLEAN: FeatureSpecValueType{
			value: "boolean",
		},
		STRING: FeatureSpecValueType{
			value: "string",
		},
		INTEGER: FeatureSpecValueType{
			value: "integer",
		},
	}
}

func (c FeatureSpecValueType) Value() string {
	return c.value
}

func (c FeatureSpecValueType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *FeatureSpecValueType) UnmarshalJSON(b []byte) error {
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
