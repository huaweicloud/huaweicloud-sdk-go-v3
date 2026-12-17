package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListFlavorsRequest Request Object
type ListFlavorsRequest struct {

	// **参数解释**：语言类型。 **约束限制**：不涉及。 **取值范围**：zh-cn、en-us。 **默认取值**：en-us。
	XLanguage *ListFlavorsRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及。 **取值范围**：application/json。 **默认取值**：application/json。
	ContentType ListFlavorsRequestContentType `json:"Content-Type"`

	// **参数解释**：引擎类型。 **约束限制**：可选。不传时返回全部引擎、全部版本的规格。 **取值范围**：hbase、doris、starrocks、clickhouse。 **默认取值**：不涉及。
	DatastoreType *ListFlavorsRequestDatastoreType `json:"datastore_type,omitempty"`

	// **参数解释**：引擎版本号。 **约束限制**：可选。不传时返回该引擎全部版本下的规格。 **取值范围**：长度 1-64 个字符，取值来自规格查询响应中的 datastore.version。 **默认取值**：不涉及。
	DatastoreVersion *string `json:"datastore_version,omitempty"`
}

func (o ListFlavorsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListFlavorsRequest struct{}"
	}

	return strings.Join([]string{"ListFlavorsRequest", string(data)}, " ")
}

type ListFlavorsRequestXLanguage struct {
	value string
}

type ListFlavorsRequestXLanguageEnum struct {
	ZH_CN ListFlavorsRequestXLanguage
	EN_US ListFlavorsRequestXLanguage
}

func GetListFlavorsRequestXLanguageEnum() ListFlavorsRequestXLanguageEnum {
	return ListFlavorsRequestXLanguageEnum{
		ZH_CN: ListFlavorsRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: ListFlavorsRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c ListFlavorsRequestXLanguage) Value() string {
	return c.value
}

func (c ListFlavorsRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListFlavorsRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type ListFlavorsRequestContentType struct {
	value string
}

type ListFlavorsRequestContentTypeEnum struct {
	APPLICATION_JSON ListFlavorsRequestContentType
}

func GetListFlavorsRequestContentTypeEnum() ListFlavorsRequestContentTypeEnum {
	return ListFlavorsRequestContentTypeEnum{
		APPLICATION_JSON: ListFlavorsRequestContentType{
			value: "application/json",
		},
	}
}

func (c ListFlavorsRequestContentType) Value() string {
	return c.value
}

func (c ListFlavorsRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListFlavorsRequestContentType) UnmarshalJSON(b []byte) error {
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

type ListFlavorsRequestDatastoreType struct {
	value string
}

type ListFlavorsRequestDatastoreTypeEnum struct {
	HBASE      ListFlavorsRequestDatastoreType
	DORIS      ListFlavorsRequestDatastoreType
	STARROCKS  ListFlavorsRequestDatastoreType
	CLICKHOUSE ListFlavorsRequestDatastoreType
}

func GetListFlavorsRequestDatastoreTypeEnum() ListFlavorsRequestDatastoreTypeEnum {
	return ListFlavorsRequestDatastoreTypeEnum{
		HBASE: ListFlavorsRequestDatastoreType{
			value: "hbase",
		},
		DORIS: ListFlavorsRequestDatastoreType{
			value: "doris",
		},
		STARROCKS: ListFlavorsRequestDatastoreType{
			value: "starrocks",
		},
		CLICKHOUSE: ListFlavorsRequestDatastoreType{
			value: "clickhouse",
		},
	}
}

func (c ListFlavorsRequestDatastoreType) Value() string {
	return c.value
}

func (c ListFlavorsRequestDatastoreType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListFlavorsRequestDatastoreType) UnmarshalJSON(b []byte) error {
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
