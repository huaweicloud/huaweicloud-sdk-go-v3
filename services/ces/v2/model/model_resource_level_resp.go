package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ResourceLevelResp **参数解释**： 资源层级。 **取值范围**： - product：云产品。 - dimension：子维度。
type ResourceLevelResp struct {
	value string
}

type ResourceLevelRespEnum struct {
	PRODUCT   ResourceLevelResp
	DIMENSION ResourceLevelResp
}

func GetResourceLevelRespEnum() ResourceLevelRespEnum {
	return ResourceLevelRespEnum{
		PRODUCT: ResourceLevelResp{
			value: "product",
		},
		DIMENSION: ResourceLevelResp{
			value: "dimension",
		},
	}
}

func (c ResourceLevelResp) Value() string {
	return c.value
}

func (c ResourceLevelResp) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ResourceLevelResp) UnmarshalJSON(b []byte) error {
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
