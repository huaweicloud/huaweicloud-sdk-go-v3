package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// CombRelationResp **参数解释**： [天翼云、移动云不支持该字段。](tag:ctc,cmcc)组合匹配参数。
type CombRelationResp struct {

	// **参数解释**： 逻辑运算符。 **取值范围**： - ALL：所有条件匹配成功。 - ANY：任意条件匹配成功。
	LogicalOperator CombRelationRespLogicalOperator `json:"logical_operator"`

	// **参数解释**： 组合匹配资源分组的匹配条件。
	Conditions []ConditionResp `json:"conditions"`
}

func (o CombRelationResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CombRelationResp struct{}"
	}

	return strings.Join([]string{"CombRelationResp", string(data)}, " ")
}

type CombRelationRespLogicalOperator struct {
	value string
}

type CombRelationRespLogicalOperatorEnum struct {
	ALL CombRelationRespLogicalOperator
	ANY CombRelationRespLogicalOperator
}

func GetCombRelationRespLogicalOperatorEnum() CombRelationRespLogicalOperatorEnum {
	return CombRelationRespLogicalOperatorEnum{
		ALL: CombRelationRespLogicalOperator{
			value: "ALL",
		},
		ANY: CombRelationRespLogicalOperator{
			value: "ANY",
		},
	}
}

func (c CombRelationRespLogicalOperator) Value() string {
	return c.value
}

func (c CombRelationRespLogicalOperator) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CombRelationRespLogicalOperator) UnmarshalJSON(b []byte) error {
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
