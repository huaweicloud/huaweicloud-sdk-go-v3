package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// AddFrequencyControlRuleRequest Request Object
type AddFrequencyControlRuleRequest struct {

	// 域名。
	DomainName string `json:"domain_name"`

	// 实例类型。 - 0：大陆。 - 1：海外。
	OverseasType *AddFrequencyControlRuleRequestOverseasType `json:"overseas_type,omitempty"`

	Body *AddFrequencyControlRuleRequestBody `json:"body,omitempty"`
}

func (o AddFrequencyControlRuleRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AddFrequencyControlRuleRequest struct{}"
	}

	return strings.Join([]string{"AddFrequencyControlRuleRequest", string(data)}, " ")
}

type AddFrequencyControlRuleRequestOverseasType struct {
	value int32
}

type AddFrequencyControlRuleRequestOverseasTypeEnum struct {
	E_0 AddFrequencyControlRuleRequestOverseasType
	E_1 AddFrequencyControlRuleRequestOverseasType
}

func GetAddFrequencyControlRuleRequestOverseasTypeEnum() AddFrequencyControlRuleRequestOverseasTypeEnum {
	return AddFrequencyControlRuleRequestOverseasTypeEnum{
		E_0: AddFrequencyControlRuleRequestOverseasType{
			value: 0,
		}, E_1: AddFrequencyControlRuleRequestOverseasType{
			value: 1,
		},
	}
}

func (c AddFrequencyControlRuleRequestOverseasType) Value() int32 {
	return c.value
}

func (c AddFrequencyControlRuleRequestOverseasType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *AddFrequencyControlRuleRequestOverseasType) UnmarshalJSON(b []byte) error {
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
