package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ExpandClusterDiskRequest Request Object
type ExpandClusterDiskRequest struct {

	// **参数解释**：集群ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.html)。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	ClusterId string `json:"cluster_id"`

	// **参数解释**：语言类型。 **约束限制**：不涉及 **取值范围**： - zh-cn：中文 - en-us：英文  **默认取值**：en-us。
	XLanguage *ExpandClusterDiskRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及 **取值范围**：application/json。 **默认取值**：不涉及
	ContentType ExpandClusterDiskRequestContentType `json:"Content-Type"`

	Body *ExpandClusterDiskRequestBody `json:"body,omitempty"`
}

func (o ExpandClusterDiskRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ExpandClusterDiskRequest struct{}"
	}

	return strings.Join([]string{"ExpandClusterDiskRequest", string(data)}, " ")
}

type ExpandClusterDiskRequestXLanguage struct {
	value string
}

type ExpandClusterDiskRequestXLanguageEnum struct {
	ZH_CN ExpandClusterDiskRequestXLanguage
	EN_US ExpandClusterDiskRequestXLanguage
}

func GetExpandClusterDiskRequestXLanguageEnum() ExpandClusterDiskRequestXLanguageEnum {
	return ExpandClusterDiskRequestXLanguageEnum{
		ZH_CN: ExpandClusterDiskRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: ExpandClusterDiskRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c ExpandClusterDiskRequestXLanguage) Value() string {
	return c.value
}

func (c ExpandClusterDiskRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ExpandClusterDiskRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type ExpandClusterDiskRequestContentType struct {
	value string
}

type ExpandClusterDiskRequestContentTypeEnum struct {
	APPLICATION_JSON ExpandClusterDiskRequestContentType
}

func GetExpandClusterDiskRequestContentTypeEnum() ExpandClusterDiskRequestContentTypeEnum {
	return ExpandClusterDiskRequestContentTypeEnum{
		APPLICATION_JSON: ExpandClusterDiskRequestContentType{
			value: "application/json",
		},
	}
}

func (c ExpandClusterDiskRequestContentType) Value() string {
	return c.value
}

func (c ExpandClusterDiskRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ExpandClusterDiskRequestContentType) UnmarshalJSON(b []byte) error {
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
