package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// CombResourceNameResp 资源名称匹配规则
type CombResourceNameResp struct {

	// **参数解释**： 资源名称条件值 **取值范围**： 长度1到128个字符
	ResourceName *string `json:"resource_name,omitempty"`

	// **参数解释**： 实例操作符，含义是真实资源的名称与资源名称条件值的运算关系。 **取值范围**： - include：表示包含 - prefix：表示前缀 - suffix：表示后缀 - notInclude：表示不包含 - equal：表示相等
	Operator CombResourceNameRespOperator `json:"operator"`

	// **参数解释**： 资源名称忽略大小写 **取值范围**： - true: 名称忽略大小写 - false: 名称不忽略大小写
	ResourceNameIsIgnoreCase *bool `json:"resource_name_is_ignore_case,omitempty"`
}

func (o CombResourceNameResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CombResourceNameResp struct{}"
	}

	return strings.Join([]string{"CombResourceNameResp", string(data)}, " ")
}

type CombResourceNameRespOperator struct {
	value string
}

type CombResourceNameRespOperatorEnum struct {
	INCLUDE     CombResourceNameRespOperator
	PREFIX      CombResourceNameRespOperator
	SUFFIX      CombResourceNameRespOperator
	NOT_INCLUDE CombResourceNameRespOperator
	EQUAL       CombResourceNameRespOperator
}

func GetCombResourceNameRespOperatorEnum() CombResourceNameRespOperatorEnum {
	return CombResourceNameRespOperatorEnum{
		INCLUDE: CombResourceNameRespOperator{
			value: "include",
		},
		PREFIX: CombResourceNameRespOperator{
			value: "prefix",
		},
		SUFFIX: CombResourceNameRespOperator{
			value: "suffix",
		},
		NOT_INCLUDE: CombResourceNameRespOperator{
			value: "notInclude",
		},
		EQUAL: CombResourceNameRespOperator{
			value: "equal",
		},
	}
}

func (c CombResourceNameRespOperator) Value() string {
	return c.value
}

func (c CombResourceNameRespOperator) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CombResourceNameRespOperator) UnmarshalJSON(b []byte) error {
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
