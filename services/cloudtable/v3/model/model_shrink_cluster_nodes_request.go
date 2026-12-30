package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ShrinkClusterNodesRequest Request Object
type ShrinkClusterNodesRequest struct {

	// **参数解释**：集群ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.html)。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	ClusterId string `json:"cluster_id"`

	// **参数解释**：语言类型。 **约束限制**：不涉及 **取值范围**： - zh-cn：中文 - en-us：英文  **默认取值**：en-us。
	XLanguage *ShrinkClusterNodesRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及 **取值范围**：application/json。 **默认取值**：不涉及
	ContentType ShrinkClusterNodesRequestContentType `json:"Content-Type"`

	Body *ShrinkClusterNodesRequestBody `json:"body,omitempty"`
}

func (o ShrinkClusterNodesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShrinkClusterNodesRequest struct{}"
	}

	return strings.Join([]string{"ShrinkClusterNodesRequest", string(data)}, " ")
}

type ShrinkClusterNodesRequestXLanguage struct {
	value string
}

type ShrinkClusterNodesRequestXLanguageEnum struct {
	ZH_CN ShrinkClusterNodesRequestXLanguage
	EN_US ShrinkClusterNodesRequestXLanguage
}

func GetShrinkClusterNodesRequestXLanguageEnum() ShrinkClusterNodesRequestXLanguageEnum {
	return ShrinkClusterNodesRequestXLanguageEnum{
		ZH_CN: ShrinkClusterNodesRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: ShrinkClusterNodesRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c ShrinkClusterNodesRequestXLanguage) Value() string {
	return c.value
}

func (c ShrinkClusterNodesRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShrinkClusterNodesRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type ShrinkClusterNodesRequestContentType struct {
	value string
}

type ShrinkClusterNodesRequestContentTypeEnum struct {
	APPLICATION_JSON ShrinkClusterNodesRequestContentType
}

func GetShrinkClusterNodesRequestContentTypeEnum() ShrinkClusterNodesRequestContentTypeEnum {
	return ShrinkClusterNodesRequestContentTypeEnum{
		APPLICATION_JSON: ShrinkClusterNodesRequestContentType{
			value: "application/json",
		},
	}
}

func (c ShrinkClusterNodesRequestContentType) Value() string {
	return c.value
}

func (c ShrinkClusterNodesRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShrinkClusterNodesRequestContentType) UnmarshalJSON(b []byte) error {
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
