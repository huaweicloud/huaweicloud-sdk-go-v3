package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListHypernodeTypesRequest Request Object
type ListHypernodeTypesRequest struct {

	// **参数解释**: 规格族名称，用于按规格族过滤查询结果。 **约束限制**: 不涉及。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **默认取值**: 不涉及。
	Family *string `json:"family,omitempty"`

	// **参数解释**: 规格售卖状态，用于按状态过滤查询结果。 **约束限制**: 不涉及。 **取值范围**:  - obt: 公测，规格处于公测阶段。 - normal: 正常，规格对所有用户开放购买。 - sellout: 售罄，规格资源已售完，暂不可购买。 - abandon: 废弃，规格已废弃，不可购买。  **默认取值**: 不涉及。
	Status *ListHypernodeTypesRequestStatus `json:"status,omitempty"`

	// **参数解释**: CPU架构，按指定架构过滤资源。 **约束限制**: 不涉及。 **取值范围**: cpu架构类型枚举值：ARM。 **默认取值**: 不涉及。
	Arch *ListHypernodeTypesRequestArch `json:"arch,omitempty"`

	// **参数解释**: 规格代次，按指定代次过滤资源。 **约束限制**: 不涉及。 **取值范围**: 规格（芯片）代次枚举值：A5（Ascend5）。 **默认取值**: 不涉及。
	Generation *ListHypernodeTypesRequestGeneration `json:"generation,omitempty"`

	// **参数解释**: 超节点规格形态，用于按规格形态过滤查询结果，区分PC16和A5-1D-POD。 **约束限制**: 不涉及。 **取值范围**:  - superpod: A5-1D-POD形态 - basepod: PC16形态  **默认取值**: 不涉及。
	HypernodeForm *ListHypernodeTypesRequestHypernodeForm `json:"hypernode_form,omitempty"`

	// **参数解释**: 分页标记，本次请求获取该标记后的资源，base64编码。 **约束限制**: 不涉及。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	Marker *string `json:"marker,omitempty"`

	// **参数解释**: 分页查询单页记录数量。 **约束限制**: 不涉及。 **取值范围**: 1~100。 **默认取值**: 20。
	Limit *int32 `json:"limit,omitempty"`
}

func (o ListHypernodeTypesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListHypernodeTypesRequest struct{}"
	}

	return strings.Join([]string{"ListHypernodeTypesRequest", string(data)}, " ")
}

type ListHypernodeTypesRequestStatus struct {
	value string
}

type ListHypernodeTypesRequestStatusEnum struct {
	OBT     ListHypernodeTypesRequestStatus
	NORMAL  ListHypernodeTypesRequestStatus
	SELLOUT ListHypernodeTypesRequestStatus
	ABANDON ListHypernodeTypesRequestStatus
}

func GetListHypernodeTypesRequestStatusEnum() ListHypernodeTypesRequestStatusEnum {
	return ListHypernodeTypesRequestStatusEnum{
		OBT: ListHypernodeTypesRequestStatus{
			value: "obt",
		},
		NORMAL: ListHypernodeTypesRequestStatus{
			value: "normal",
		},
		SELLOUT: ListHypernodeTypesRequestStatus{
			value: "sellout",
		},
		ABANDON: ListHypernodeTypesRequestStatus{
			value: "abandon",
		},
	}
}

func (c ListHypernodeTypesRequestStatus) Value() string {
	return c.value
}

func (c ListHypernodeTypesRequestStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListHypernodeTypesRequestStatus) UnmarshalJSON(b []byte) error {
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

type ListHypernodeTypesRequestArch struct {
	value string
}

type ListHypernodeTypesRequestArchEnum struct {
	ARM ListHypernodeTypesRequestArch
}

func GetListHypernodeTypesRequestArchEnum() ListHypernodeTypesRequestArchEnum {
	return ListHypernodeTypesRequestArchEnum{
		ARM: ListHypernodeTypesRequestArch{
			value: "ARM",
		},
	}
}

func (c ListHypernodeTypesRequestArch) Value() string {
	return c.value
}

func (c ListHypernodeTypesRequestArch) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListHypernodeTypesRequestArch) UnmarshalJSON(b []byte) error {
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

type ListHypernodeTypesRequestGeneration struct {
	value string
}

type ListHypernodeTypesRequestGenerationEnum struct {
	A5 ListHypernodeTypesRequestGeneration
}

func GetListHypernodeTypesRequestGenerationEnum() ListHypernodeTypesRequestGenerationEnum {
	return ListHypernodeTypesRequestGenerationEnum{
		A5: ListHypernodeTypesRequestGeneration{
			value: "A5",
		},
	}
}

func (c ListHypernodeTypesRequestGeneration) Value() string {
	return c.value
}

func (c ListHypernodeTypesRequestGeneration) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListHypernodeTypesRequestGeneration) UnmarshalJSON(b []byte) error {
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

type ListHypernodeTypesRequestHypernodeForm struct {
	value string
}

type ListHypernodeTypesRequestHypernodeFormEnum struct {
	SUPERPOD ListHypernodeTypesRequestHypernodeForm
	BASEPOD  ListHypernodeTypesRequestHypernodeForm
}

func GetListHypernodeTypesRequestHypernodeFormEnum() ListHypernodeTypesRequestHypernodeFormEnum {
	return ListHypernodeTypesRequestHypernodeFormEnum{
		SUPERPOD: ListHypernodeTypesRequestHypernodeForm{
			value: "superpod",
		},
		BASEPOD: ListHypernodeTypesRequestHypernodeForm{
			value: "basepod",
		},
	}
}

func (c ListHypernodeTypesRequestHypernodeForm) Value() string {
	return c.value
}

func (c ListHypernodeTypesRequestHypernodeForm) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListHypernodeTypesRequestHypernodeForm) UnmarshalJSON(b []byte) error {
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
