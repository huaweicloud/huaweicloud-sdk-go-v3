package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ShowClusterDetailRequest Request Object
type ShowClusterDetailRequest struct {

	// **参数解释**：集群 ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.xml)。 **约束限制**：不涉及。 **取值范围**：长度 1-255 个字符。 **默认取值**：不涉及。
	ClusterId string `json:"cluster_id"`

	// **参数解释**：语言类型。 **约束限制**：不涉及。 **取值范围**：zh-cn、en-us。 **默认取值**：en-us。
	XLanguage *ShowClusterDetailRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及。 **取值范围**：application/json。 **默认取值**：application/json。
	ContentType ShowClusterDetailRequestContentType `json:"Content-Type"`
}

func (o ShowClusterDetailRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowClusterDetailRequest struct{}"
	}

	return strings.Join([]string{"ShowClusterDetailRequest", string(data)}, " ")
}

type ShowClusterDetailRequestXLanguage struct {
	value string
}

type ShowClusterDetailRequestXLanguageEnum struct {
	ZH_CN ShowClusterDetailRequestXLanguage
	EN_US ShowClusterDetailRequestXLanguage
}

func GetShowClusterDetailRequestXLanguageEnum() ShowClusterDetailRequestXLanguageEnum {
	return ShowClusterDetailRequestXLanguageEnum{
		ZH_CN: ShowClusterDetailRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: ShowClusterDetailRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c ShowClusterDetailRequestXLanguage) Value() string {
	return c.value
}

func (c ShowClusterDetailRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowClusterDetailRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type ShowClusterDetailRequestContentType struct {
	value string
}

type ShowClusterDetailRequestContentTypeEnum struct {
	APPLICATION_JSON ShowClusterDetailRequestContentType
}

func GetShowClusterDetailRequestContentTypeEnum() ShowClusterDetailRequestContentTypeEnum {
	return ShowClusterDetailRequestContentTypeEnum{
		APPLICATION_JSON: ShowClusterDetailRequestContentType{
			value: "application/json",
		},
	}
}

func (c ShowClusterDetailRequestContentType) Value() string {
	return c.value
}

func (c ShowClusterDetailRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowClusterDetailRequestContentType) UnmarshalJSON(b []byte) error {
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
