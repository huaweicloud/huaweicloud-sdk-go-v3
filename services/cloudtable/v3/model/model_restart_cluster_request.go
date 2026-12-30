package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// RestartClusterRequest Request Object
type RestartClusterRequest struct {

	// **参数解释**：集群ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.html)。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	ClusterId string `json:"cluster_id"`

	// **参数解释**：语言类型。 **约束限制**：不涉及 **取值范围**： - zh-cn：中文 - en-us：英文  **默认取值**：en-us。
	XLanguage *RestartClusterRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及 **取值范围**：application/json。 **默认取值**：不涉及
	ContentType RestartClusterRequestContentType `json:"Content-Type"`

	Body *RestartClusterRequestBody `json:"body,omitempty"`
}

func (o RestartClusterRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RestartClusterRequest struct{}"
	}

	return strings.Join([]string{"RestartClusterRequest", string(data)}, " ")
}

type RestartClusterRequestXLanguage struct {
	value string
}

type RestartClusterRequestXLanguageEnum struct {
	ZH_CN RestartClusterRequestXLanguage
	EN_US RestartClusterRequestXLanguage
}

func GetRestartClusterRequestXLanguageEnum() RestartClusterRequestXLanguageEnum {
	return RestartClusterRequestXLanguageEnum{
		ZH_CN: RestartClusterRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: RestartClusterRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c RestartClusterRequestXLanguage) Value() string {
	return c.value
}

func (c RestartClusterRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *RestartClusterRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type RestartClusterRequestContentType struct {
	value string
}

type RestartClusterRequestContentTypeEnum struct {
	APPLICATION_JSON RestartClusterRequestContentType
}

func GetRestartClusterRequestContentTypeEnum() RestartClusterRequestContentTypeEnum {
	return RestartClusterRequestContentTypeEnum{
		APPLICATION_JSON: RestartClusterRequestContentType{
			value: "application/json",
		},
	}
}

func (c RestartClusterRequestContentType) Value() string {
	return c.value
}

func (c RestartClusterRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *RestartClusterRequestContentType) UnmarshalJSON(b []byte) error {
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
