package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ShowClusterJobRequest Request Object
type ShowClusterJobRequest struct {

	// **参数解释**：异步任务ID。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字组成，且长度为1-64个字符。 **默认取值**：不涉及
	JobId string `json:"job_id"`

	// **参数解释**：语言类型。 **约束限制**：不涉及 **取值范围**： - zh-cn：中文 - en-us：英文  **默认取值**：en-us。
	XLanguage *ShowClusterJobRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及 **取值范围**：application/json。 **默认取值**：不涉及
	ContentType ShowClusterJobRequestContentType `json:"Content-Type"`
}

func (o ShowClusterJobRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowClusterJobRequest struct{}"
	}

	return strings.Join([]string{"ShowClusterJobRequest", string(data)}, " ")
}

type ShowClusterJobRequestXLanguage struct {
	value string
}

type ShowClusterJobRequestXLanguageEnum struct {
	ZH_CN ShowClusterJobRequestXLanguage
	EN_US ShowClusterJobRequestXLanguage
}

func GetShowClusterJobRequestXLanguageEnum() ShowClusterJobRequestXLanguageEnum {
	return ShowClusterJobRequestXLanguageEnum{
		ZH_CN: ShowClusterJobRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: ShowClusterJobRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c ShowClusterJobRequestXLanguage) Value() string {
	return c.value
}

func (c ShowClusterJobRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowClusterJobRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type ShowClusterJobRequestContentType struct {
	value string
}

type ShowClusterJobRequestContentTypeEnum struct {
	APPLICATION_JSON ShowClusterJobRequestContentType
}

func GetShowClusterJobRequestContentTypeEnum() ShowClusterJobRequestContentTypeEnum {
	return ShowClusterJobRequestContentTypeEnum{
		APPLICATION_JSON: ShowClusterJobRequestContentType{
			value: "application/json",
		},
	}
}

func (c ShowClusterJobRequestContentType) Value() string {
	return c.value
}

func (c ShowClusterJobRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowClusterJobRequestContentType) UnmarshalJSON(b []byte) error {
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
