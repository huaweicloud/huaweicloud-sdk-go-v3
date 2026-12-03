package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListSkillInstallationsRequest Request Object
type ListSkillInstallationsRequest struct {

	// 语言，用于国际化。 - en-us：英文 - zh-cn：中文
	XLanguage *ListSkillInstallationsRequestXLanguage `json:"X-Language,omitempty"`

	Body *QuerySkillInstallationsReq `json:"body,omitempty"`
}

func (o ListSkillInstallationsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListSkillInstallationsRequest struct{}"
	}

	return strings.Join([]string{"ListSkillInstallationsRequest", string(data)}, " ")
}

type ListSkillInstallationsRequestXLanguage struct {
	value string
}

type ListSkillInstallationsRequestXLanguageEnum struct {
	EN_US ListSkillInstallationsRequestXLanguage
	ZH_CN ListSkillInstallationsRequestXLanguage
}

func GetListSkillInstallationsRequestXLanguageEnum() ListSkillInstallationsRequestXLanguageEnum {
	return ListSkillInstallationsRequestXLanguageEnum{
		EN_US: ListSkillInstallationsRequestXLanguage{
			value: "en-us",
		},
		ZH_CN: ListSkillInstallationsRequestXLanguage{
			value: "zh-cn",
		},
	}
}

func (c ListSkillInstallationsRequestXLanguage) Value() string {
	return c.value
}

func (c ListSkillInstallationsRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListSkillInstallationsRequestXLanguage) UnmarshalJSON(b []byte) error {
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
