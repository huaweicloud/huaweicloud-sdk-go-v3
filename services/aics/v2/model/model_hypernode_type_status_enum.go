package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// HypernodeTypeStatusEnum 超节点规格售卖状态： - obt: 公测，规格处于公测阶段。 - normal: 正常，规格对所有用户开放购买。 - sellout: 售罄，规格资源已售完，暂不可购买。 - abandon: 废弃，规格已废弃，不可购买。
type HypernodeTypeStatusEnum struct {
	value string
}

type HypernodeTypeStatusEnumEnum struct {
	OBT     HypernodeTypeStatusEnum
	NORMAL  HypernodeTypeStatusEnum
	SELLOUT HypernodeTypeStatusEnum
	ABANDON HypernodeTypeStatusEnum
}

func GetHypernodeTypeStatusEnumEnum() HypernodeTypeStatusEnumEnum {
	return HypernodeTypeStatusEnumEnum{
		OBT: HypernodeTypeStatusEnum{
			value: "obt",
		},
		NORMAL: HypernodeTypeStatusEnum{
			value: "normal",
		},
		SELLOUT: HypernodeTypeStatusEnum{
			value: "sellout",
		},
		ABANDON: HypernodeTypeStatusEnum{
			value: "abandon",
		},
	}
}

func (c HypernodeTypeStatusEnum) Value() string {
	return c.value
}

func (c HypernodeTypeStatusEnum) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *HypernodeTypeStatusEnum) UnmarshalJSON(b []byte) error {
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
