package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListSkillInstallationEventsRequest Request Object
type ListSkillInstallationEventsRequest struct {

	// 语言，用于国际化。 - en-us：英文 - zh-cn：中文
	XLanguage *ListSkillInstallationEventsRequestXLanguage `json:"X-Language,omitempty"`

	Body *QuerySkillInstallationEventsReq `json:"body,omitempty"`
}

func (o ListSkillInstallationEventsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListSkillInstallationEventsRequest struct{}"
	}

	return strings.Join([]string{"ListSkillInstallationEventsRequest", string(data)}, " ")
}

type ListSkillInstallationEventsRequestXLanguage struct {
	value string
}

type ListSkillInstallationEventsRequestXLanguageEnum struct {
	EN_US ListSkillInstallationEventsRequestXLanguage
	ZH_CN ListSkillInstallationEventsRequestXLanguage
}

func GetListSkillInstallationEventsRequestXLanguageEnum() ListSkillInstallationEventsRequestXLanguageEnum {
	return ListSkillInstallationEventsRequestXLanguageEnum{
		EN_US: ListSkillInstallationEventsRequestXLanguage{
			value: "en-us",
		},
		ZH_CN: ListSkillInstallationEventsRequestXLanguage{
			value: "zh-cn",
		},
	}
}

func (c ListSkillInstallationEventsRequestXLanguage) Value() string {
	return c.value
}

func (c ListSkillInstallationEventsRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListSkillInstallationEventsRequestXLanguage) UnmarshalJSON(b []byte) error {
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
