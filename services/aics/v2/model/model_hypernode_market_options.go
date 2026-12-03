package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

type HypernodeMarketOptions struct {

	// **参数解释**: 付费类型。 **约束限制**: 不涉及。 **取值范围**:  - prePaid: 包周期付费。 - postPaid: 按需付费。  **默认取值**: prePaid。
	ChargingMode HypernodeMarketOptionsChargingMode `json:"charging_mode"`

	// **参数解释**: 是否自动支付。 **约束限制**: 不涉及。 **取值范围**:  - true: 自动支付。 - false: 不自动支付。  **默认取值**: false。
	IsAutoPay *bool `json:"is_auto_pay,omitempty"`

	// **参数解释**: 是否自动续费。 **约束限制**: 不涉及。 **取值范围**:  - true: 自动续费。 - false: 不自动续费。  **默认取值**: false。
	IsAutoRenew *bool `json:"is_auto_renew,omitempty"`

	// **参数解释**: 订购周期数量。 **约束限制**: 按订购周期类型限制： - 包月（period_type=MONTH）：1~9 - 包年（period_type=YEAR）：1~5 **取值范围**: 包月：1~9；包年：1~5。 **默认取值**: 不涉及。
	PeriodNum *int32 `json:"period_num,omitempty"`

	// **参数解释**: 订购周期类型。 **约束限制**: 不涉及。 **取值范围**:  - MONTH: 月。 - YEAR: 年。  **默认取值**: 不涉及。
	PeriodType *HypernodeMarketOptionsPeriodType `json:"period_type,omitempty"`

	// **参数解释**: CBC传递的云服务控制台URL地址。 **约束限制**: 仅CBC付费完成后，需要跳转对应console界面场景使用。 **取值范围**: 长度为1-1024。 **默认取值**: 不涉及。
	CloudserviceConsoleUrl *string `json:"cloudservice_console_url,omitempty"`

	// **参数解释**: 折扣信息。 **约束限制**: 不涉及。 **取值范围**: 长度为1-64。 **默认取值**: 不涉及。
	PromotionInfo *string `json:"promotion_info,omitempty"`
}

func (o HypernodeMarketOptions) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "HypernodeMarketOptions struct{}"
	}

	return strings.Join([]string{"HypernodeMarketOptions", string(data)}, " ")
}

type HypernodeMarketOptionsChargingMode struct {
	value string
}

type HypernodeMarketOptionsChargingModeEnum struct {
	PRE_PAID  HypernodeMarketOptionsChargingMode
	POST_PAID HypernodeMarketOptionsChargingMode
}

func GetHypernodeMarketOptionsChargingModeEnum() HypernodeMarketOptionsChargingModeEnum {
	return HypernodeMarketOptionsChargingModeEnum{
		PRE_PAID: HypernodeMarketOptionsChargingMode{
			value: "prePaid",
		},
		POST_PAID: HypernodeMarketOptionsChargingMode{
			value: "postPaid",
		},
	}
}

func (c HypernodeMarketOptionsChargingMode) Value() string {
	return c.value
}

func (c HypernodeMarketOptionsChargingMode) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *HypernodeMarketOptionsChargingMode) UnmarshalJSON(b []byte) error {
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

type HypernodeMarketOptionsPeriodType struct {
	value string
}

type HypernodeMarketOptionsPeriodTypeEnum struct {
	MONTH HypernodeMarketOptionsPeriodType
	YEAR  HypernodeMarketOptionsPeriodType
}

func GetHypernodeMarketOptionsPeriodTypeEnum() HypernodeMarketOptionsPeriodTypeEnum {
	return HypernodeMarketOptionsPeriodTypeEnum{
		MONTH: HypernodeMarketOptionsPeriodType{
			value: "MONTH",
		},
		YEAR: HypernodeMarketOptionsPeriodType{
			value: "YEAR",
		},
	}
}

func (c HypernodeMarketOptionsPeriodType) Value() string {
	return c.value
}

func (c HypernodeMarketOptionsPeriodType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *HypernodeMarketOptionsPeriodType) UnmarshalJSON(b []byte) error {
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
