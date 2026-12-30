package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// DeleteBackupRequest Request Object
type DeleteBackupRequest struct {

	// **参数解释**：集群ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.html)。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	ClusterId string `json:"cluster_id"`

	// **参数解释**：备份ID。 **约束限制**：不涉及 **取值范围**：由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	BackupId string `json:"backup_id"`

	// **参数解释**：语言类型。 **约束限制**：不涉及 **取值范围**： - zh-cn：中文 - en-us：英文  **默认取值**：en-us。
	XLanguage *DeleteBackupRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及 **取值范围**：application/json。 **默认取值**：不涉及
	ContentType DeleteBackupRequestContentType `json:"Content-Type"`
}

func (o DeleteBackupRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteBackupRequest struct{}"
	}

	return strings.Join([]string{"DeleteBackupRequest", string(data)}, " ")
}

type DeleteBackupRequestXLanguage struct {
	value string
}

type DeleteBackupRequestXLanguageEnum struct {
	ZH_CN DeleteBackupRequestXLanguage
	EN_US DeleteBackupRequestXLanguage
}

func GetDeleteBackupRequestXLanguageEnum() DeleteBackupRequestXLanguageEnum {
	return DeleteBackupRequestXLanguageEnum{
		ZH_CN: DeleteBackupRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: DeleteBackupRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c DeleteBackupRequestXLanguage) Value() string {
	return c.value
}

func (c DeleteBackupRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *DeleteBackupRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type DeleteBackupRequestContentType struct {
	value string
}

type DeleteBackupRequestContentTypeEnum struct {
	APPLICATION_JSON DeleteBackupRequestContentType
}

func GetDeleteBackupRequestContentTypeEnum() DeleteBackupRequestContentTypeEnum {
	return DeleteBackupRequestContentTypeEnum{
		APPLICATION_JSON: DeleteBackupRequestContentType{
			value: "application/json",
		},
	}
}

func (c DeleteBackupRequestContentType) Value() string {
	return c.value
}

func (c DeleteBackupRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *DeleteBackupRequestContentType) UnmarshalJSON(b []byte) error {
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
