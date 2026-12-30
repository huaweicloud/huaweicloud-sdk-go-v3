package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// AddClusterDiskRequest Request Object
type AddClusterDiskRequest struct {

	// **参数解释**：集群ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.html)。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	ClusterId string `json:"cluster_id"`

	// **参数解释**：语言类型。 **约束限制**：不涉及 **取值范围**： - zh-cn：中文 - en-us：英文  **默认取值**：en-us。
	XLanguage *AddClusterDiskRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及 **取值范围**：application/json。 **默认取值**：不涉及
	ContentType AddClusterDiskRequestContentType `json:"Content-Type"`

	Body *AddClusterDiskRequestBody `json:"body,omitempty"`
}

func (o AddClusterDiskRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AddClusterDiskRequest struct{}"
	}

	return strings.Join([]string{"AddClusterDiskRequest", string(data)}, " ")
}

type AddClusterDiskRequestXLanguage struct {
	value string
}

type AddClusterDiskRequestXLanguageEnum struct {
	ZH_CN AddClusterDiskRequestXLanguage
	EN_US AddClusterDiskRequestXLanguage
}

func GetAddClusterDiskRequestXLanguageEnum() AddClusterDiskRequestXLanguageEnum {
	return AddClusterDiskRequestXLanguageEnum{
		ZH_CN: AddClusterDiskRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: AddClusterDiskRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c AddClusterDiskRequestXLanguage) Value() string {
	return c.value
}

func (c AddClusterDiskRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *AddClusterDiskRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type AddClusterDiskRequestContentType struct {
	value string
}

type AddClusterDiskRequestContentTypeEnum struct {
	APPLICATION_JSON AddClusterDiskRequestContentType
}

func GetAddClusterDiskRequestContentTypeEnum() AddClusterDiskRequestContentTypeEnum {
	return AddClusterDiskRequestContentTypeEnum{
		APPLICATION_JSON: AddClusterDiskRequestContentType{
			value: "application/json",
		},
	}
}

func (c AddClusterDiskRequestContentType) Value() string {
	return c.value
}

func (c AddClusterDiskRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *AddClusterDiskRequestContentType) UnmarshalJSON(b []byte) error {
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
