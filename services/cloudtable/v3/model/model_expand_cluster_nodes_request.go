package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ExpandClusterNodesRequest Request Object
type ExpandClusterNodesRequest struct {

	// **参数解释**：集群ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.html)。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	ClusterId string `json:"cluster_id"`

	// **参数解释**：语言类型。 **约束限制**：不涉及 **取值范围**： - zh-cn：中文 - en-us：英文  **默认取值**：en-us。
	XLanguage *ExpandClusterNodesRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及 **取值范围**：application/json。 **默认取值**：不涉及
	ContentType ExpandClusterNodesRequestContentType `json:"Content-Type"`

	Body *ExpandClusterNodesRequestBody `json:"body,omitempty"`
}

func (o ExpandClusterNodesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ExpandClusterNodesRequest struct{}"
	}

	return strings.Join([]string{"ExpandClusterNodesRequest", string(data)}, " ")
}

type ExpandClusterNodesRequestXLanguage struct {
	value string
}

type ExpandClusterNodesRequestXLanguageEnum struct {
	ZH_CN ExpandClusterNodesRequestXLanguage
	EN_US ExpandClusterNodesRequestXLanguage
}

func GetExpandClusterNodesRequestXLanguageEnum() ExpandClusterNodesRequestXLanguageEnum {
	return ExpandClusterNodesRequestXLanguageEnum{
		ZH_CN: ExpandClusterNodesRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: ExpandClusterNodesRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c ExpandClusterNodesRequestXLanguage) Value() string {
	return c.value
}

func (c ExpandClusterNodesRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ExpandClusterNodesRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type ExpandClusterNodesRequestContentType struct {
	value string
}

type ExpandClusterNodesRequestContentTypeEnum struct {
	APPLICATION_JSON ExpandClusterNodesRequestContentType
}

func GetExpandClusterNodesRequestContentTypeEnum() ExpandClusterNodesRequestContentTypeEnum {
	return ExpandClusterNodesRequestContentTypeEnum{
		APPLICATION_JSON: ExpandClusterNodesRequestContentType{
			value: "application/json",
		},
	}
}

func (c ExpandClusterNodesRequestContentType) Value() string {
	return c.value
}

func (c ExpandClusterNodesRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ExpandClusterNodesRequestContentType) UnmarshalJSON(b []byte) error {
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
