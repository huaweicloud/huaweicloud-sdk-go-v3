package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// CreateClusterRequest Request Object
type CreateClusterRequest struct {

	// **参数解释**：语言类型。 **约束限制**：不涉及。 **取值范围**：zh-cn、en-us。 **默认取值**：en-us。
	XLanguage *CreateClusterRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及。 **取值范围**：application/json。 **默认取值**：application/json。
	ContentType CreateClusterRequestContentType `json:"Content-Type"`

	Body *CreateClusterRequestBody `json:"body,omitempty"`
}

func (o CreateClusterRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateClusterRequest struct{}"
	}

	return strings.Join([]string{"CreateClusterRequest", string(data)}, " ")
}

type CreateClusterRequestXLanguage struct {
	value string
}

type CreateClusterRequestXLanguageEnum struct {
	ZH_CN CreateClusterRequestXLanguage
	EN_US CreateClusterRequestXLanguage
}

func GetCreateClusterRequestXLanguageEnum() CreateClusterRequestXLanguageEnum {
	return CreateClusterRequestXLanguageEnum{
		ZH_CN: CreateClusterRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: CreateClusterRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c CreateClusterRequestXLanguage) Value() string {
	return c.value
}

func (c CreateClusterRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CreateClusterRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type CreateClusterRequestContentType struct {
	value string
}

type CreateClusterRequestContentTypeEnum struct {
	APPLICATION_JSON CreateClusterRequestContentType
}

func GetCreateClusterRequestContentTypeEnum() CreateClusterRequestContentTypeEnum {
	return CreateClusterRequestContentTypeEnum{
		APPLICATION_JSON: CreateClusterRequestContentType{
			value: "application/json",
		},
	}
}

func (c CreateClusterRequestContentType) Value() string {
	return c.value
}

func (c CreateClusterRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CreateClusterRequestContentType) UnmarshalJSON(b []byte) error {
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
