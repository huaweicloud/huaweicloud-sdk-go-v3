package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// CancelBackupRestoreTaskRequest Request Object
type CancelBackupRestoreTaskRequest struct {

	// **参数解释**：集群ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.html)。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	ClusterId string `json:"cluster_id"`

	// **参数解释**：备份恢复任务ID。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字以及“-”组成，且长度为1-64个字符 **默认取值**：不涉及
	TaskId string `json:"task_id"`

	// **参数解释**：语言类型。 **约束限制**：不涉及 **取值范围**： - zh-cn：中文 - en-us：英文  **默认取值**：en-us。
	XLanguage *CancelBackupRestoreTaskRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及 **取值范围**：application/json。 **默认取值**：不涉及
	ContentType CancelBackupRestoreTaskRequestContentType `json:"Content-Type"`
}

func (o CancelBackupRestoreTaskRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CancelBackupRestoreTaskRequest struct{}"
	}

	return strings.Join([]string{"CancelBackupRestoreTaskRequest", string(data)}, " ")
}

type CancelBackupRestoreTaskRequestXLanguage struct {
	value string
}

type CancelBackupRestoreTaskRequestXLanguageEnum struct {
	ZH_CN CancelBackupRestoreTaskRequestXLanguage
	EN_US CancelBackupRestoreTaskRequestXLanguage
}

func GetCancelBackupRestoreTaskRequestXLanguageEnum() CancelBackupRestoreTaskRequestXLanguageEnum {
	return CancelBackupRestoreTaskRequestXLanguageEnum{
		ZH_CN: CancelBackupRestoreTaskRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: CancelBackupRestoreTaskRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c CancelBackupRestoreTaskRequestXLanguage) Value() string {
	return c.value
}

func (c CancelBackupRestoreTaskRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CancelBackupRestoreTaskRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type CancelBackupRestoreTaskRequestContentType struct {
	value string
}

type CancelBackupRestoreTaskRequestContentTypeEnum struct {
	APPLICATION_JSON CancelBackupRestoreTaskRequestContentType
}

func GetCancelBackupRestoreTaskRequestContentTypeEnum() CancelBackupRestoreTaskRequestContentTypeEnum {
	return CancelBackupRestoreTaskRequestContentTypeEnum{
		APPLICATION_JSON: CancelBackupRestoreTaskRequestContentType{
			value: "application/json",
		},
	}
}

func (c CancelBackupRestoreTaskRequestContentType) Value() string {
	return c.value
}

func (c CancelBackupRestoreTaskRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CancelBackupRestoreTaskRequestContentType) UnmarshalJSON(b []byte) error {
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
