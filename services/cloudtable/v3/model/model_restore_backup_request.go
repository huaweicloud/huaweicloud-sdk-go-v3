package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// RestoreBackupRequest Request Object
type RestoreBackupRequest struct {

	// **参数解释**：集群ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.html)。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	ClusterId string `json:"cluster_id"`

	// **参数解释**：备份ID。 **约束限制**：不涉及 **取值范围**：由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	BackupId string `json:"backup_id"`

	// **参数解释**：语言类型。 **约束限制**：不涉及 **取值范围**： - zh-cn：中文 - en-us：英文  **默认取值**：en-us。
	XLanguage *RestoreBackupRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及 **取值范围**：application/json。 **默认取值**：不涉及
	ContentType RestoreBackupRequestContentType `json:"Content-Type"`

	Body *RestoreBackupRequestBody `json:"body,omitempty"`
}

func (o RestoreBackupRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RestoreBackupRequest struct{}"
	}

	return strings.Join([]string{"RestoreBackupRequest", string(data)}, " ")
}

type RestoreBackupRequestXLanguage struct {
	value string
}

type RestoreBackupRequestXLanguageEnum struct {
	ZH_CN RestoreBackupRequestXLanguage
	EN_US RestoreBackupRequestXLanguage
}

func GetRestoreBackupRequestXLanguageEnum() RestoreBackupRequestXLanguageEnum {
	return RestoreBackupRequestXLanguageEnum{
		ZH_CN: RestoreBackupRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: RestoreBackupRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c RestoreBackupRequestXLanguage) Value() string {
	return c.value
}

func (c RestoreBackupRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *RestoreBackupRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type RestoreBackupRequestContentType struct {
	value string
}

type RestoreBackupRequestContentTypeEnum struct {
	APPLICATION_JSON RestoreBackupRequestContentType
}

func GetRestoreBackupRequestContentTypeEnum() RestoreBackupRequestContentTypeEnum {
	return RestoreBackupRequestContentTypeEnum{
		APPLICATION_JSON: RestoreBackupRequestContentType{
			value: "application/json",
		},
	}
}

func (c RestoreBackupRequestContentType) Value() string {
	return c.value
}

func (c RestoreBackupRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *RestoreBackupRequestContentType) UnmarshalJSON(b []byte) error {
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
