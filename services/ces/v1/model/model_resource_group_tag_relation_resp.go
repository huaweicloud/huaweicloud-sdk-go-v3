package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ResourceGroupTagRelationResp **参数解释**： 标签的匹配规则
type ResourceGroupTagRelationResp struct {

	// **参数解释**： TMS标签键规范 **取值范围**： 长度为1~128个字符。
	Key *string `json:"key,omitempty"`

	// **参数解释**： tag操作符，含义是标签key与value的关系。 **取值范围**： - include: 表示包含 - prefix: 表示前缀 - suffix: 表示后缀 - notInclude: 表示不包含 - equal: 表示相等，当operator为equal，value为空字符串时表示为全部。 - all: 表示全部
	Operator *ResourceGroupTagRelationRespOperator `json:"operator,omitempty"`

	// **参数解释**： TMS标签值规范。 **取值范围**： 长度为0~43个字符。
	Value *string `json:"value,omitempty"`
}

func (o ResourceGroupTagRelationResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ResourceGroupTagRelationResp struct{}"
	}

	return strings.Join([]string{"ResourceGroupTagRelationResp", string(data)}, " ")
}

type ResourceGroupTagRelationRespOperator struct {
	value string
}

type ResourceGroupTagRelationRespOperatorEnum struct {
	INCLUDE     ResourceGroupTagRelationRespOperator
	PREFIX      ResourceGroupTagRelationRespOperator
	SUFFIX      ResourceGroupTagRelationRespOperator
	NOT_INCLUDE ResourceGroupTagRelationRespOperator
	EQUAL       ResourceGroupTagRelationRespOperator
	ALL         ResourceGroupTagRelationRespOperator
}

func GetResourceGroupTagRelationRespOperatorEnum() ResourceGroupTagRelationRespOperatorEnum {
	return ResourceGroupTagRelationRespOperatorEnum{
		INCLUDE: ResourceGroupTagRelationRespOperator{
			value: "include",
		},
		PREFIX: ResourceGroupTagRelationRespOperator{
			value: "prefix",
		},
		SUFFIX: ResourceGroupTagRelationRespOperator{
			value: "suffix",
		},
		NOT_INCLUDE: ResourceGroupTagRelationRespOperator{
			value: "notInclude",
		},
		EQUAL: ResourceGroupTagRelationRespOperator{
			value: "equal",
		},
		ALL: ResourceGroupTagRelationRespOperator{
			value: "all",
		},
	}
}

func (c ResourceGroupTagRelationRespOperator) Value() string {
	return c.value
}

func (c ResourceGroupTagRelationRespOperator) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ResourceGroupTagRelationRespOperator) UnmarshalJSON(b []byte) error {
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
