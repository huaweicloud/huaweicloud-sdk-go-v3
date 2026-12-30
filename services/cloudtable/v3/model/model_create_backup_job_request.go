package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// CreateBackupJobRequest Request Object
type CreateBackupJobRequest struct {

	// **参数解释**：集群ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.html)。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	ClusterId string `json:"cluster_id"`

	// **参数解释**：语言类型。 **约束限制**：不涉及 **取值范围**： - zh-cn：中文 - en-us：英文  **默认取值**：en-us。
	XLanguage *CreateBackupJobRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及 **取值范围**：application/json。 **默认取值**：不涉及
	ContentType CreateBackupJobRequestContentType `json:"Content-Type"`

	Body *CreateBackupJobRequestBody `json:"body,omitempty"`
}

func (o CreateBackupJobRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateBackupJobRequest struct{}"
	}

	return strings.Join([]string{"CreateBackupJobRequest", string(data)}, " ")
}

type CreateBackupJobRequestXLanguage struct {
	value string
}

type CreateBackupJobRequestXLanguageEnum struct {
	ZH_CN CreateBackupJobRequestXLanguage
	EN_US CreateBackupJobRequestXLanguage
}

func GetCreateBackupJobRequestXLanguageEnum() CreateBackupJobRequestXLanguageEnum {
	return CreateBackupJobRequestXLanguageEnum{
		ZH_CN: CreateBackupJobRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: CreateBackupJobRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c CreateBackupJobRequestXLanguage) Value() string {
	return c.value
}

func (c CreateBackupJobRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CreateBackupJobRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type CreateBackupJobRequestContentType struct {
	value string
}

type CreateBackupJobRequestContentTypeEnum struct {
	APPLICATION_JSON CreateBackupJobRequestContentType
}

func GetCreateBackupJobRequestContentTypeEnum() CreateBackupJobRequestContentTypeEnum {
	return CreateBackupJobRequestContentTypeEnum{
		APPLICATION_JSON: CreateBackupJobRequestContentType{
			value: "application/json",
		},
	}
}

func (c CreateBackupJobRequestContentType) Value() string {
	return c.value
}

func (c CreateBackupJobRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CreateBackupJobRequestContentType) UnmarshalJSON(b []byte) error {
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
