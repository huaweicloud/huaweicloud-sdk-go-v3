package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// InstanceResp **参数解释**： 资源名称匹配参数
type InstanceResp struct {

	// **参数解释**： 云产品名称 **取值范围**： 长度为0到128个字符。
	ProductName string `json:"product_name"`

	// **参数解释**： 逻辑运算符 **取值范围**： - ALL：所有条件匹配成功 - ANY：任意条件匹配成功
	LogicalOperator InstanceRespLogicalOperator `json:"logical_operator"`

	// **参数解释**： 资源名称匹配参数数组
	InstanceNames []ResourceNameItemResp `json:"instance_names"`
}

func (o InstanceResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "InstanceResp struct{}"
	}

	return strings.Join([]string{"InstanceResp", string(data)}, " ")
}

type InstanceRespLogicalOperator struct {
	value string
}

type InstanceRespLogicalOperatorEnum struct {
	ALL InstanceRespLogicalOperator
	ANY InstanceRespLogicalOperator
}

func GetInstanceRespLogicalOperatorEnum() InstanceRespLogicalOperatorEnum {
	return InstanceRespLogicalOperatorEnum{
		ALL: InstanceRespLogicalOperator{
			value: "ALL",
		},
		ANY: InstanceRespLogicalOperator{
			value: "ANY",
		},
	}
}

func (c InstanceRespLogicalOperator) Value() string {
	return c.value
}

func (c InstanceRespLogicalOperator) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *InstanceRespLogicalOperator) UnmarshalJSON(b []byte) error {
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
