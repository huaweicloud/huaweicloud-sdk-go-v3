package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListClickHouseShardsRequest Request Object
type ListClickHouseShardsRequest struct {

	// **参数解释**：集群ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.html)。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	ClusterId string `json:"cluster_id"`

	// **参数解释**：语言类型。 **约束限制**：不涉及 **取值范围**： - zh-cn：中文 - en-us：英文  **默认取值**：en-us。
	XLanguage *ListClickHouseShardsRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及 **取值范围**：application/json。 **默认取值**：不涉及
	ContentType ListClickHouseShardsRequestContentType `json:"Content-Type"`
}

func (o ListClickHouseShardsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListClickHouseShardsRequest struct{}"
	}

	return strings.Join([]string{"ListClickHouseShardsRequest", string(data)}, " ")
}

type ListClickHouseShardsRequestXLanguage struct {
	value string
}

type ListClickHouseShardsRequestXLanguageEnum struct {
	ZH_CN ListClickHouseShardsRequestXLanguage
	EN_US ListClickHouseShardsRequestXLanguage
}

func GetListClickHouseShardsRequestXLanguageEnum() ListClickHouseShardsRequestXLanguageEnum {
	return ListClickHouseShardsRequestXLanguageEnum{
		ZH_CN: ListClickHouseShardsRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: ListClickHouseShardsRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c ListClickHouseShardsRequestXLanguage) Value() string {
	return c.value
}

func (c ListClickHouseShardsRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListClickHouseShardsRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type ListClickHouseShardsRequestContentType struct {
	value string
}

type ListClickHouseShardsRequestContentTypeEnum struct {
	APPLICATION_JSON ListClickHouseShardsRequestContentType
}

func GetListClickHouseShardsRequestContentTypeEnum() ListClickHouseShardsRequestContentTypeEnum {
	return ListClickHouseShardsRequestContentTypeEnum{
		APPLICATION_JSON: ListClickHouseShardsRequestContentType{
			value: "application/json",
		},
	}
}

func (c ListClickHouseShardsRequestContentType) Value() string {
	return c.value
}

func (c ListClickHouseShardsRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListClickHouseShardsRequestContentType) UnmarshalJSON(b []byte) error {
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
