package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// FlavorCreatingStepVo 支持按步长批量创建节点的信息。
type FlavorCreatingStepVo struct {
	DisplayInfo *DisplayInfo `json:"displayInfo,omitempty"`

	// **参数解释**：步长。 **取值范围**：不涉及。
	Step *int32 `json:"step,omitempty"`

	// **参数解释**：批量类型。 **取值范围**：不涉及。
	Type *FlavorCreatingStepVoType `json:"type,omitempty"`
}

func (o FlavorCreatingStepVo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "FlavorCreatingStepVo struct{}"
	}

	return strings.Join([]string{"FlavorCreatingStepVo", string(data)}, " ")
}

type FlavorCreatingStepVoType struct {
	value string
}

type FlavorCreatingStepVoTypeEnum struct {
	RACK          FlavorCreatingStepVoType
	HYPERINSTANCE FlavorCreatingStepVoType
	EMPTY         FlavorCreatingStepVoType
}

func GetFlavorCreatingStepVoTypeEnum() FlavorCreatingStepVoTypeEnum {
	return FlavorCreatingStepVoTypeEnum{
		RACK: FlavorCreatingStepVoType{
			value: "rack",
		},
		HYPERINSTANCE: FlavorCreatingStepVoType{
			value: "hyperinstance",
		},
		EMPTY: FlavorCreatingStepVoType{
			value: "",
		},
	}
}

func (c FlavorCreatingStepVoType) Value() string {
	return c.value
}

func (c FlavorCreatingStepVoType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *FlavorCreatingStepVoType) UnmarshalJSON(b []byte) error {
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
