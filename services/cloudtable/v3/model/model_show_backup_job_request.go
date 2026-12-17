package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ShowBackupJobRequest Request Object
type ShowBackupJobRequest struct {

	// **参数解释**：集群 ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.xml)。 **约束限制**：不涉及。 **取值范围**：长度 1-255 个字符。 **默认取值**：不涉及。
	ClusterId string `json:"cluster_id"`

	// **参数解释**：备份任务 ID，同时也是定时任务 ID。 **约束限制**：必填。 **取值范围**：长度 1-255，匹配 ^[a-zA-Z0-9_-]{1,255}$。 **默认取值**：不涉及。
	JobId string `json:"job_id"`

	// **参数解释**：语言类型。 **约束限制**：不涉及。 **取值范围**：zh-cn、en-us。 **默认取值**：en-us。
	XLanguage *ShowBackupJobRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及。 **取值范围**：application/json。 **默认取值**：application/json。
	ContentType ShowBackupJobRequestContentType `json:"Content-Type"`
}

func (o ShowBackupJobRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowBackupJobRequest struct{}"
	}

	return strings.Join([]string{"ShowBackupJobRequest", string(data)}, " ")
}

type ShowBackupJobRequestXLanguage struct {
	value string
}

type ShowBackupJobRequestXLanguageEnum struct {
	ZH_CN ShowBackupJobRequestXLanguage
	EN_US ShowBackupJobRequestXLanguage
}

func GetShowBackupJobRequestXLanguageEnum() ShowBackupJobRequestXLanguageEnum {
	return ShowBackupJobRequestXLanguageEnum{
		ZH_CN: ShowBackupJobRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: ShowBackupJobRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c ShowBackupJobRequestXLanguage) Value() string {
	return c.value
}

func (c ShowBackupJobRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowBackupJobRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type ShowBackupJobRequestContentType struct {
	value string
}

type ShowBackupJobRequestContentTypeEnum struct {
	APPLICATION_JSON ShowBackupJobRequestContentType
}

func GetShowBackupJobRequestContentTypeEnum() ShowBackupJobRequestContentTypeEnum {
	return ShowBackupJobRequestContentTypeEnum{
		APPLICATION_JSON: ShowBackupJobRequestContentType{
			value: "application/json",
		},
	}
}

func (c ShowBackupJobRequestContentType) Value() string {
	return c.value
}

func (c ShowBackupJobRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowBackupJobRequestContentType) UnmarshalJSON(b []byte) error {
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
