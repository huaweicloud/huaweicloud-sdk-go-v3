package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListI18nsRequest Request Object
type ListI18nsRequest struct {

	// **参数解释**: 国际化语言 **约束限制**: 不涉及。 **取值范围**: - zh-cn：中文。 - en-us：英文。 - es-us：西班牙语。 - pt-br：葡萄牙语。 **默认取值**: en-us。
	XLanguage *ListI18nsRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释** 分页起始值。 **约束限制** 不涉及。 **取值范围** 在[0,1000000000]区间内。 **默认取值** 0
	Offset *int32 `json:"offset,omitempty"`

	// **参数解释** 分页查询时每页的条目数。 **约束限制** 不涉及。 **取值范围** 在[1,10000]区间内。 **默认取值** 10000
	Limit *int32 `json:"limit,omitempty"`
}

func (o ListI18nsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListI18nsRequest struct{}"
	}

	return strings.Join([]string{"ListI18nsRequest", string(data)}, " ")
}

type ListI18nsRequestXLanguage struct {
	value string
}

type ListI18nsRequestXLanguageEnum struct {
	ZH_CN ListI18nsRequestXLanguage
	EN_US ListI18nsRequestXLanguage
	ES_US ListI18nsRequestXLanguage
	PT_BR ListI18nsRequestXLanguage
}

func GetListI18nsRequestXLanguageEnum() ListI18nsRequestXLanguageEnum {
	return ListI18nsRequestXLanguageEnum{
		ZH_CN: ListI18nsRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: ListI18nsRequestXLanguage{
			value: "en-us",
		},
		ES_US: ListI18nsRequestXLanguage{
			value: "es-us",
		},
		PT_BR: ListI18nsRequestXLanguage{
			value: "pt-br",
		},
	}
}

func (c ListI18nsRequestXLanguage) Value() string {
	return c.value
}

func (c ListI18nsRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListI18nsRequestXLanguage) UnmarshalJSON(b []byte) error {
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
