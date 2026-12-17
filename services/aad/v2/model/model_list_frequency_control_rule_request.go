package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListFrequencyControlRuleRequest Request Object
type ListFrequencyControlRuleRequest struct {

	// 域名
	DomainName *string `json:"domain_name,omitempty"`

	// 防护区域，默认0。 - 0：大陆。 - 1：海外。
	OverseasType *ListFrequencyControlRuleRequestOverseasType `json:"overseas_type,omitempty"`
}

func (o ListFrequencyControlRuleRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListFrequencyControlRuleRequest struct{}"
	}

	return strings.Join([]string{"ListFrequencyControlRuleRequest", string(data)}, " ")
}

type ListFrequencyControlRuleRequestOverseasType struct {
	value int32
}

type ListFrequencyControlRuleRequestOverseasTypeEnum struct {
	E_1 ListFrequencyControlRuleRequestOverseasType
	E_0 ListFrequencyControlRuleRequestOverseasType
}

func GetListFrequencyControlRuleRequestOverseasTypeEnum() ListFrequencyControlRuleRequestOverseasTypeEnum {
	return ListFrequencyControlRuleRequestOverseasTypeEnum{
		E_1: ListFrequencyControlRuleRequestOverseasType{
			value: 1,
		}, E_0: ListFrequencyControlRuleRequestOverseasType{
			value: 0,
		},
	}
}

func (c ListFrequencyControlRuleRequestOverseasType) Value() int32 {
	return c.value
}

func (c ListFrequencyControlRuleRequestOverseasType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListFrequencyControlRuleRequestOverseasType) UnmarshalJSON(b []byte) error {
	myConverter := converter.StringConverterFactory("int32")
	if myConverter == nil {
		return errors.New("unsupported StringConverter type: int32")
	}

	interf, err := myConverter.CovertStringToInterface(strings.Trim(string(b[:]), "\""))
	if err != nil {
		return err
	}

	if val, ok := interf.(int32); ok {
		c.value = val
		return nil
	} else {
		return errors.New("convert enum data to int32 error")
	}
}
