package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// BatchUpgradeInstancesRequest Request Object
type BatchUpgradeInstancesRequest struct {

	// 语言。
	XLanguage *BatchUpgradeInstancesRequestXLanguage `json:"X-Language,omitempty"`

	Body *BatchUpgradeRequestBody `json:"body,omitempty"`
}

func (o BatchUpgradeInstancesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchUpgradeInstancesRequest struct{}"
	}

	return strings.Join([]string{"BatchUpgradeInstancesRequest", string(data)}, " ")
}

type BatchUpgradeInstancesRequestXLanguage struct {
	value string
}

type BatchUpgradeInstancesRequestXLanguageEnum struct {
	ZH_CN BatchUpgradeInstancesRequestXLanguage
	EN_US BatchUpgradeInstancesRequestXLanguage
}

func GetBatchUpgradeInstancesRequestXLanguageEnum() BatchUpgradeInstancesRequestXLanguageEnum {
	return BatchUpgradeInstancesRequestXLanguageEnum{
		ZH_CN: BatchUpgradeInstancesRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: BatchUpgradeInstancesRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c BatchUpgradeInstancesRequestXLanguage) Value() string {
	return c.value
}

func (c BatchUpgradeInstancesRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *BatchUpgradeInstancesRequestXLanguage) UnmarshalJSON(b []byte) error {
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
