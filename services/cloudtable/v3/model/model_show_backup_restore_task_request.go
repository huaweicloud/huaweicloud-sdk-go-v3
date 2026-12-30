package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ShowBackupRestoreTaskRequest Request Object
type ShowBackupRestoreTaskRequest struct {

	// **参数解释**：集群ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.html)。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	ClusterId string `json:"cluster_id"`

	// **参数解释**：备份恢复任务ID。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字以及“-”组成，且长度为1-64个字符 **默认取值**：不涉及
	TaskId string `json:"task_id"`

	// **参数解释**：语言类型。 **约束限制**：不涉及 **取值范围**： - zh-cn：中文 - en-us：英文  **默认取值**：en-us。
	XLanguage *ShowBackupRestoreTaskRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及 **取值范围**：application/json。 **默认取值**：不涉及
	ContentType ShowBackupRestoreTaskRequestContentType `json:"Content-Type"`
}

func (o ShowBackupRestoreTaskRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowBackupRestoreTaskRequest struct{}"
	}

	return strings.Join([]string{"ShowBackupRestoreTaskRequest", string(data)}, " ")
}

type ShowBackupRestoreTaskRequestXLanguage struct {
	value string
}

type ShowBackupRestoreTaskRequestXLanguageEnum struct {
	ZH_CN ShowBackupRestoreTaskRequestXLanguage
	EN_US ShowBackupRestoreTaskRequestXLanguage
}

func GetShowBackupRestoreTaskRequestXLanguageEnum() ShowBackupRestoreTaskRequestXLanguageEnum {
	return ShowBackupRestoreTaskRequestXLanguageEnum{
		ZH_CN: ShowBackupRestoreTaskRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: ShowBackupRestoreTaskRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c ShowBackupRestoreTaskRequestXLanguage) Value() string {
	return c.value
}

func (c ShowBackupRestoreTaskRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowBackupRestoreTaskRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type ShowBackupRestoreTaskRequestContentType struct {
	value string
}

type ShowBackupRestoreTaskRequestContentTypeEnum struct {
	APPLICATION_JSON ShowBackupRestoreTaskRequestContentType
}

func GetShowBackupRestoreTaskRequestContentTypeEnum() ShowBackupRestoreTaskRequestContentTypeEnum {
	return ShowBackupRestoreTaskRequestContentTypeEnum{
		APPLICATION_JSON: ShowBackupRestoreTaskRequestContentType{
			value: "application/json",
		},
	}
}

func (c ShowBackupRestoreTaskRequestContentType) Value() string {
	return c.value
}

func (c ShowBackupRestoreTaskRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowBackupRestoreTaskRequestContentType) UnmarshalJSON(b []byte) error {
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
