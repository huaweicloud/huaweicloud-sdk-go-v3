package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// DeleteBackupJobRequest Request Object
type DeleteBackupJobRequest struct {

	// **参数解释**：集群 ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.xml)。 **约束限制**：不涉及。 **取值范围**：长度 1-255 个字符。 **默认取值**：不涉及。
	ClusterId string `json:"cluster_id"`

	// **参数解释**：备份任务 ID，同时也是定时任务 ID。 **约束限制**：必填。 **取值范围**：长度 1-255，匹配 ^[a-zA-Z0-9_-]{1,255}$。 **默认取值**：不涉及。
	JobId string `json:"job_id"`

	// **参数解释**：是否删除该备份任务创建的备份。默认为false，仅删除备份任务配置。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：false。
	IsDeleteBackups *bool `json:"is_delete_backups,omitempty"`

	// **参数解释**：语言类型。 **约束限制**：不涉及。 **取值范围**：zh-cn、en-us。 **默认取值**：en-us。
	XLanguage *DeleteBackupJobRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及。 **取值范围**：application/json。 **默认取值**：application/json。
	ContentType DeleteBackupJobRequestContentType `json:"Content-Type"`
}

func (o DeleteBackupJobRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteBackupJobRequest struct{}"
	}

	return strings.Join([]string{"DeleteBackupJobRequest", string(data)}, " ")
}

type DeleteBackupJobRequestXLanguage struct {
	value string
}

type DeleteBackupJobRequestXLanguageEnum struct {
	ZH_CN DeleteBackupJobRequestXLanguage
	EN_US DeleteBackupJobRequestXLanguage
}

func GetDeleteBackupJobRequestXLanguageEnum() DeleteBackupJobRequestXLanguageEnum {
	return DeleteBackupJobRequestXLanguageEnum{
		ZH_CN: DeleteBackupJobRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: DeleteBackupJobRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c DeleteBackupJobRequestXLanguage) Value() string {
	return c.value
}

func (c DeleteBackupJobRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *DeleteBackupJobRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type DeleteBackupJobRequestContentType struct {
	value string
}

type DeleteBackupJobRequestContentTypeEnum struct {
	APPLICATION_JSON DeleteBackupJobRequestContentType
}

func GetDeleteBackupJobRequestContentTypeEnum() DeleteBackupJobRequestContentTypeEnum {
	return DeleteBackupJobRequestContentTypeEnum{
		APPLICATION_JSON: DeleteBackupJobRequestContentType{
			value: "application/json",
		},
	}
}

func (c DeleteBackupJobRequestContentType) Value() string {
	return c.value
}

func (c DeleteBackupJobRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *DeleteBackupJobRequestContentType) UnmarshalJSON(b []byte) error {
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
