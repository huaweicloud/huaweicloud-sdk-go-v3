package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListNodeTypesRequest Request Object
type ListNodeTypesRequest struct {

	// **参数解释**: 规格售卖状态，用于按状态过滤查询结果。 **约束限制**: 不涉及。 **取值范围**:  - obt: 公测，规格处于公测阶段。 - normal: 正常，规格对所有用户开放购买。 - sellout: 售罄，规格资源已售完，暂不可购买。 - abandon: 废弃，规格已废弃，不可购买。  **默认取值**: 不涉及。
	Status *ListNodeTypesRequestStatus `json:"status,omitempty"`

	// **参数解释**: CPU架构，按指定架构过滤资源。 **约束限制**: 不涉及。 **取值范围**: cpu架构类型枚举值：ARM。 **默认取值**: 不涉及。
	Arch *ListNodeTypesRequestArch `json:"arch,omitempty"`

	// **参数解释**: 规格代次，按指定代次过滤资源。 **约束限制**: 不涉及。 **取值范围**: 规格（芯片）代次枚举值：A5（Ascend5）。 **默认取值**: 不涉及。
	Generation *ListNodeTypesRequestGeneration `json:"generation,omitempty"`

	// **参数解释**: 分页标记，本次请求获取该标记后的资源，base64编码。 **约束限制**: 不涉及。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	Marker *string `json:"marker,omitempty"`

	// **参数解释**: 分页查询单页记录数量。 **约束限制**: 不涉及。 **取值范围**: 1~100。 **默认取值**: 20。
	Limit *int32 `json:"limit,omitempty"`
}

func (o ListNodeTypesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListNodeTypesRequest struct{}"
	}

	return strings.Join([]string{"ListNodeTypesRequest", string(data)}, " ")
}

type ListNodeTypesRequestStatus struct {
	value string
}

type ListNodeTypesRequestStatusEnum struct {
	OBT     ListNodeTypesRequestStatus
	NORMAL  ListNodeTypesRequestStatus
	SELLOUT ListNodeTypesRequestStatus
	ABANDON ListNodeTypesRequestStatus
}

func GetListNodeTypesRequestStatusEnum() ListNodeTypesRequestStatusEnum {
	return ListNodeTypesRequestStatusEnum{
		OBT: ListNodeTypesRequestStatus{
			value: "obt",
		},
		NORMAL: ListNodeTypesRequestStatus{
			value: "normal",
		},
		SELLOUT: ListNodeTypesRequestStatus{
			value: "sellout",
		},
		ABANDON: ListNodeTypesRequestStatus{
			value: "abandon",
		},
	}
}

func (c ListNodeTypesRequestStatus) Value() string {
	return c.value
}

func (c ListNodeTypesRequestStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListNodeTypesRequestStatus) UnmarshalJSON(b []byte) error {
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

type ListNodeTypesRequestArch struct {
	value string
}

type ListNodeTypesRequestArchEnum struct {
	ARM ListNodeTypesRequestArch
}

func GetListNodeTypesRequestArchEnum() ListNodeTypesRequestArchEnum {
	return ListNodeTypesRequestArchEnum{
		ARM: ListNodeTypesRequestArch{
			value: "ARM",
		},
	}
}

func (c ListNodeTypesRequestArch) Value() string {
	return c.value
}

func (c ListNodeTypesRequestArch) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListNodeTypesRequestArch) UnmarshalJSON(b []byte) error {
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

type ListNodeTypesRequestGeneration struct {
	value string
}

type ListNodeTypesRequestGenerationEnum struct {
	A5 ListNodeTypesRequestGeneration
}

func GetListNodeTypesRequestGenerationEnum() ListNodeTypesRequestGenerationEnum {
	return ListNodeTypesRequestGenerationEnum{
		A5: ListNodeTypesRequestGeneration{
			value: "A5",
		},
	}
}

func (c ListNodeTypesRequestGeneration) Value() string {
	return c.value
}

func (c ListNodeTypesRequestGeneration) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListNodeTypesRequestGeneration) UnmarshalJSON(b []byte) error {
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
