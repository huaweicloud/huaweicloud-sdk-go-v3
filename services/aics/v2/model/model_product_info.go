package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ProductInfo 超节点规格&节点规格的产品信息
type ProductInfo struct {

	// **参数解释**: 超节点规格&节点规格支持的计费模式，用于确定资源的付费方式。 **取值范围**:  - prePaid: 包周期计费 - postPaid: 按需计费 - prePaid,postPaid: 同时支持包周期和按需计费
	ChargeMode ProductInfoChargeMode `json:"charge_mode"`

	// **参数解释**: 服务类型，用于标识该规格所属的服务类别。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	ServiceType string `json:"service_type"`

	// **参数解释**: 资源类型，用于标识该规格对应的资源类别。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	ResourceType string `json:"resource_type"`

	// **参数解释**: 资源规格编码，用于在计费系统中唯一标识该规格对应的资源规格。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	ResourceSpecCode string `json:"resource_spec_code"`
}

func (o ProductInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ProductInfo struct{}"
	}

	return strings.Join([]string{"ProductInfo", string(data)}, " ")
}

type ProductInfoChargeMode struct {
	value string
}

type ProductInfoChargeModeEnum struct {
	PRE_PAID          ProductInfoChargeMode
	POST_PAID         ProductInfoChargeMode
	PRE_PAIDPOST_PAID ProductInfoChargeMode
}

func GetProductInfoChargeModeEnum() ProductInfoChargeModeEnum {
	return ProductInfoChargeModeEnum{
		PRE_PAID: ProductInfoChargeMode{
			value: "prePaid",
		},
		POST_PAID: ProductInfoChargeMode{
			value: "postPaid",
		},
		PRE_PAIDPOST_PAID: ProductInfoChargeMode{
			value: "prePaid,postPaid",
		},
	}
}

func (c ProductInfoChargeMode) Value() string {
	return c.value
}

func (c ProductInfoChargeMode) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ProductInfoChargeMode) UnmarshalJSON(b []byte) error {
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
