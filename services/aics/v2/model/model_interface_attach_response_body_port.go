package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// InterfaceAttachResponseBodyPort **参数解释** : 网卡信息。 **取值范围** : 不涉及。
type InterfaceAttachResponseBodyPort struct {

	// **参数解释** : 网卡ID。 **取值范围** : 不涉及。
	PortId *string `json:"port_id,omitempty"`

	// **参数解释**: 网卡状态。 **取值范围**:  - ACTIVE：网卡状态正常。 - INACTIVE：网卡状态异常。
	PortStatus *InterfaceAttachResponseBodyPortPortStatus `json:"port_status,omitempty"`

	// **参数解释** : 子网ID。 **取值范围** : 不涉及。
	SubnetId *string `json:"subnet_id,omitempty"`
}

func (o InterfaceAttachResponseBodyPort) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "InterfaceAttachResponseBodyPort struct{}"
	}

	return strings.Join([]string{"InterfaceAttachResponseBodyPort", string(data)}, " ")
}

type InterfaceAttachResponseBodyPortPortStatus struct {
	value string
}

type InterfaceAttachResponseBodyPortPortStatusEnum struct {
	ACTIVE   InterfaceAttachResponseBodyPortPortStatus
	INACTIVE InterfaceAttachResponseBodyPortPortStatus
}

func GetInterfaceAttachResponseBodyPortPortStatusEnum() InterfaceAttachResponseBodyPortPortStatusEnum {
	return InterfaceAttachResponseBodyPortPortStatusEnum{
		ACTIVE: InterfaceAttachResponseBodyPortPortStatus{
			value: "ACTIVE",
		},
		INACTIVE: InterfaceAttachResponseBodyPortPortStatus{
			value: "INACTIVE",
		},
	}
}

func (c InterfaceAttachResponseBodyPortPortStatus) Value() string {
	return c.value
}

func (c InterfaceAttachResponseBodyPortPortStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *InterfaceAttachResponseBodyPortPortStatus) UnmarshalJSON(b []byte) error {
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
