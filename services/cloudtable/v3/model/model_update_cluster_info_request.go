package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// UpdateClusterInfoRequest Request Object
type UpdateClusterInfoRequest struct {

	// **参数解释**：语言类型。 **约束限制**：不涉及。 **取值范围**：zh-cn、en-us。 **默认取值**：en-us。
	XLanguage *UpdateClusterInfoRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及。 **取值范围**：application/json。 **默认取值**：application/json。
	ContentType UpdateClusterInfoRequestContentType `json:"Content-Type"`

	// **参数解释**：集群 ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.xml)。 **约束限制**：不涉及。 **取值范围**：长度 1-255 个字符。 **默认取值**：不涉及。
	ClusterId string `json:"cluster_id"`

	Body *UpdateClusterInfoRequestBody `json:"body,omitempty"`
}

func (o UpdateClusterInfoRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateClusterInfoRequest struct{}"
	}

	return strings.Join([]string{"UpdateClusterInfoRequest", string(data)}, " ")
}

type UpdateClusterInfoRequestXLanguage struct {
	value string
}

type UpdateClusterInfoRequestXLanguageEnum struct {
	ZH_CN UpdateClusterInfoRequestXLanguage
	EN_US UpdateClusterInfoRequestXLanguage
}

func GetUpdateClusterInfoRequestXLanguageEnum() UpdateClusterInfoRequestXLanguageEnum {
	return UpdateClusterInfoRequestXLanguageEnum{
		ZH_CN: UpdateClusterInfoRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: UpdateClusterInfoRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c UpdateClusterInfoRequestXLanguage) Value() string {
	return c.value
}

func (c UpdateClusterInfoRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *UpdateClusterInfoRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type UpdateClusterInfoRequestContentType struct {
	value string
}

type UpdateClusterInfoRequestContentTypeEnum struct {
	APPLICATION_JSON UpdateClusterInfoRequestContentType
}

func GetUpdateClusterInfoRequestContentTypeEnum() UpdateClusterInfoRequestContentTypeEnum {
	return UpdateClusterInfoRequestContentTypeEnum{
		APPLICATION_JSON: UpdateClusterInfoRequestContentType{
			value: "application/json",
		},
	}
}

func (c UpdateClusterInfoRequestContentType) Value() string {
	return c.value
}

func (c UpdateClusterInfoRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *UpdateClusterInfoRequestContentType) UnmarshalJSON(b []byte) error {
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
