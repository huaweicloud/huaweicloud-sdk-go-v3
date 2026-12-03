package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// HypernodeResponseBodyMarketInfo **参数解释**: 计费模式信息。 **取值范围**: 不涉及。
type HypernodeResponseBodyMarketInfo struct {

	// **参数解释**: 付费类型。 **取值范围**:  - prePaid: 包周期付费。 - postPaid: 按需计费。
	ChargingMode *HypernodeResponseBodyMarketInfoChargingMode `json:"charging_mode,omitempty"`

	// **参数解释**: 订单ID。 **取值范围**: 不涉及。
	OrderId *string `json:"order_id,omitempty"`
}

func (o HypernodeResponseBodyMarketInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "HypernodeResponseBodyMarketInfo struct{}"
	}

	return strings.Join([]string{"HypernodeResponseBodyMarketInfo", string(data)}, " ")
}

type HypernodeResponseBodyMarketInfoChargingMode struct {
	value string
}

type HypernodeResponseBodyMarketInfoChargingModeEnum struct {
	PRE_PAID  HypernodeResponseBodyMarketInfoChargingMode
	POST_PAID HypernodeResponseBodyMarketInfoChargingMode
}

func GetHypernodeResponseBodyMarketInfoChargingModeEnum() HypernodeResponseBodyMarketInfoChargingModeEnum {
	return HypernodeResponseBodyMarketInfoChargingModeEnum{
		PRE_PAID: HypernodeResponseBodyMarketInfoChargingMode{
			value: "prePaid",
		},
		POST_PAID: HypernodeResponseBodyMarketInfoChargingMode{
			value: "postPaid",
		},
	}
}

func (c HypernodeResponseBodyMarketInfoChargingMode) Value() string {
	return c.value
}

func (c HypernodeResponseBodyMarketInfoChargingMode) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *HypernodeResponseBodyMarketInfoChargingMode) UnmarshalJSON(b []byte) error {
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
