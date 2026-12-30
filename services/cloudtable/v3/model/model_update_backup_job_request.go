package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// UpdateBackupJobRequest Request Object
type UpdateBackupJobRequest struct {

	// **参数解释**：集群ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.html)。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	ClusterId string `json:"cluster_id"`

	// **参数解释**：语言类型。 **约束限制**：不涉及 **取值范围**： - zh-cn：中文 - en-us：英文  **默认取值**：en-us。
	XLanguage *UpdateBackupJobRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及 **取值范围**：application/json。 **默认取值**：不涉及
	ContentType UpdateBackupJobRequestContentType `json:"Content-Type"`

	// **参数解释**：备份任务ID，同时也是定时任务ID。 **约束限制**：不涉及 **取值范围**：由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	JobId string `json:"job_id"`

	Body *UpdateBackupJobRequestBody `json:"body,omitempty"`
}

func (o UpdateBackupJobRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateBackupJobRequest struct{}"
	}

	return strings.Join([]string{"UpdateBackupJobRequest", string(data)}, " ")
}

type UpdateBackupJobRequestXLanguage struct {
	value string
}

type UpdateBackupJobRequestXLanguageEnum struct {
	ZH_CN UpdateBackupJobRequestXLanguage
	EN_US UpdateBackupJobRequestXLanguage
}

func GetUpdateBackupJobRequestXLanguageEnum() UpdateBackupJobRequestXLanguageEnum {
	return UpdateBackupJobRequestXLanguageEnum{
		ZH_CN: UpdateBackupJobRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: UpdateBackupJobRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c UpdateBackupJobRequestXLanguage) Value() string {
	return c.value
}

func (c UpdateBackupJobRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *UpdateBackupJobRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type UpdateBackupJobRequestContentType struct {
	value string
}

type UpdateBackupJobRequestContentTypeEnum struct {
	APPLICATION_JSON UpdateBackupJobRequestContentType
}

func GetUpdateBackupJobRequestContentTypeEnum() UpdateBackupJobRequestContentTypeEnum {
	return UpdateBackupJobRequestContentTypeEnum{
		APPLICATION_JSON: UpdateBackupJobRequestContentType{
			value: "application/json",
		},
	}
}

func (c UpdateBackupJobRequestContentType) Value() string {
	return c.value
}

func (c UpdateBackupJobRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *UpdateBackupJobRequestContentType) UnmarshalJSON(b []byte) error {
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
