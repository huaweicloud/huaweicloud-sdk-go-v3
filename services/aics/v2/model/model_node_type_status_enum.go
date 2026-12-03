package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// NodeTypeStatusEnum 节点规格售卖状态： - obt: 公测，规格处于公测阶段。 - normal: 正常，规格对所有用户开放购买。 - sellout: 售罄，规格资源已售完，暂不可购买。 - abandon: 废弃，规格已废弃，不可购买。
type NodeTypeStatusEnum struct {
	value string
}

type NodeTypeStatusEnumEnum struct {
	OBT     NodeTypeStatusEnum
	NORMAL  NodeTypeStatusEnum
	SELLOUT NodeTypeStatusEnum
	ABANDON NodeTypeStatusEnum
}

func GetNodeTypeStatusEnumEnum() NodeTypeStatusEnumEnum {
	return NodeTypeStatusEnumEnum{
		OBT: NodeTypeStatusEnum{
			value: "obt",
		},
		NORMAL: NodeTypeStatusEnum{
			value: "normal",
		},
		SELLOUT: NodeTypeStatusEnum{
			value: "sellout",
		},
		ABANDON: NodeTypeStatusEnum{
			value: "abandon",
		},
	}
}

func (c NodeTypeStatusEnum) Value() string {
	return c.value
}

func (c NodeTypeStatusEnum) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *NodeTypeStatusEnum) UnmarshalJSON(b []byte) error {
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
