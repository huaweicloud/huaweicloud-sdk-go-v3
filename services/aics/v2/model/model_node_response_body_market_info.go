package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// NodeResponseBodyMarketInfo **参数解释** : 计费信息。 **取值范围** : 不涉及。
type NodeResponseBodyMarketInfo struct {

	// **参数解释**: 付费类型。 **取值范围**:  - prePaid：包周期付费。 - postPaid: 按需付费。
	ChargingMode *NodeResponseBodyMarketInfoChargingMode `json:"charging_mode,omitempty"`

	// **参数解释** : 订单ID。 **取值范围** : 长度1-128，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	OrderId *string `json:"order_id,omitempty"`
}

func (o NodeResponseBodyMarketInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NodeResponseBodyMarketInfo struct{}"
	}

	return strings.Join([]string{"NodeResponseBodyMarketInfo", string(data)}, " ")
}

type NodeResponseBodyMarketInfoChargingMode struct {
	value string
}

type NodeResponseBodyMarketInfoChargingModeEnum struct {
	PRE_PAID  NodeResponseBodyMarketInfoChargingMode
	POST_PAID NodeResponseBodyMarketInfoChargingMode
}

func GetNodeResponseBodyMarketInfoChargingModeEnum() NodeResponseBodyMarketInfoChargingModeEnum {
	return NodeResponseBodyMarketInfoChargingModeEnum{
		PRE_PAID: NodeResponseBodyMarketInfoChargingMode{
			value: "prePaid",
		},
		POST_PAID: NodeResponseBodyMarketInfoChargingMode{
			value: "postPaid",
		},
	}
}

func (c NodeResponseBodyMarketInfoChargingMode) Value() string {
	return c.value
}

func (c NodeResponseBodyMarketInfoChargingMode) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *NodeResponseBodyMarketInfoChargingMode) UnmarshalJSON(b []byte) error {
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
