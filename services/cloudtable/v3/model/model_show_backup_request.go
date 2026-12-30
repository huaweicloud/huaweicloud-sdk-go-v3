package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ShowBackupRequest Request Object
type ShowBackupRequest struct {

	// **参数解释**：集群ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.html)。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	ClusterId string `json:"cluster_id"`

	// **参数解释**：备份ID。 **约束限制**：不涉及 **取值范围**：由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	BackupId string `json:"backup_id"`

	// **参数解释**：语言类型。 **约束限制**：不涉及 **取值范围**： - zh-cn：中文 - en-us：英文  **默认取值**：en-us。
	XLanguage *ShowBackupRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及 **取值范围**：application/json。 **默认取值**：不涉及
	ContentType ShowBackupRequestContentType `json:"Content-Type"`
}

func (o ShowBackupRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowBackupRequest struct{}"
	}

	return strings.Join([]string{"ShowBackupRequest", string(data)}, " ")
}

type ShowBackupRequestXLanguage struct {
	value string
}

type ShowBackupRequestXLanguageEnum struct {
	ZH_CN ShowBackupRequestXLanguage
	EN_US ShowBackupRequestXLanguage
}

func GetShowBackupRequestXLanguageEnum() ShowBackupRequestXLanguageEnum {
	return ShowBackupRequestXLanguageEnum{
		ZH_CN: ShowBackupRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: ShowBackupRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c ShowBackupRequestXLanguage) Value() string {
	return c.value
}

func (c ShowBackupRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowBackupRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type ShowBackupRequestContentType struct {
	value string
}

type ShowBackupRequestContentTypeEnum struct {
	APPLICATION_JSON ShowBackupRequestContentType
}

func GetShowBackupRequestContentTypeEnum() ShowBackupRequestContentTypeEnum {
	return ShowBackupRequestContentTypeEnum{
		APPLICATION_JSON: ShowBackupRequestContentType{
			value: "application/json",
		},
	}
}

func (c ShowBackupRequestContentType) Value() string {
	return c.value
}

func (c ShowBackupRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowBackupRequestContentType) UnmarshalJSON(b []byte) error {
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
