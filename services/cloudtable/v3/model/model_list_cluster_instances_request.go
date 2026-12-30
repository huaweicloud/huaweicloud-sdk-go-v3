package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListClusterInstancesRequest Request Object
type ListClusterInstancesRequest struct {

	// **参数解释**：集群ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.html)。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	ClusterId string `json:"cluster_id"`

	// **参数解释**：语言类型。 **约束限制**：不涉及 **取值范围**： - zh-cn：中文 - en-us：英文  **默认取值**：en-us。
	XLanguage *ListClusterInstancesRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及 **取值范围**：application/json。 **默认取值**：不涉及
	ContentType ListClusterInstancesRequestContentType `json:"Content-Type"`
}

func (o ListClusterInstancesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListClusterInstancesRequest struct{}"
	}

	return strings.Join([]string{"ListClusterInstancesRequest", string(data)}, " ")
}

type ListClusterInstancesRequestXLanguage struct {
	value string
}

type ListClusterInstancesRequestXLanguageEnum struct {
	ZH_CN ListClusterInstancesRequestXLanguage
	EN_US ListClusterInstancesRequestXLanguage
}

func GetListClusterInstancesRequestXLanguageEnum() ListClusterInstancesRequestXLanguageEnum {
	return ListClusterInstancesRequestXLanguageEnum{
		ZH_CN: ListClusterInstancesRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: ListClusterInstancesRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c ListClusterInstancesRequestXLanguage) Value() string {
	return c.value
}

func (c ListClusterInstancesRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListClusterInstancesRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type ListClusterInstancesRequestContentType struct {
	value string
}

type ListClusterInstancesRequestContentTypeEnum struct {
	APPLICATION_JSON ListClusterInstancesRequestContentType
}

func GetListClusterInstancesRequestContentTypeEnum() ListClusterInstancesRequestContentTypeEnum {
	return ListClusterInstancesRequestContentTypeEnum{
		APPLICATION_JSON: ListClusterInstancesRequestContentType{
			value: "application/json",
		},
	}
}

func (c ListClusterInstancesRequestContentType) Value() string {
	return c.value
}

func (c ListClusterInstancesRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListClusterInstancesRequestContentType) UnmarshalJSON(b []byte) error {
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
