package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

type EventExecuteOptions struct {

	// 宿主机ID
	HostId *string `json:"host_id,omitempty"`

	// 本地盘设备名
	Device *string `json:"device,omitempty"`

	// 本地盘挂载唯一标识
	Wwn *string `json:"wwn,omitempty"`

	// 本地盘序列号
	SerialNumber *string `json:"serial_number,omitempty"`

	// flavorID
	ResizeTargetFlavorId *string `json:"resize_target_flavor_id,omitempty"`

	Executor *EventExecuteOptionsExecutor `json:"executor,omitempty"`

	UserVisible *bool `json:"user_visible,omitempty"`
}

func (o EventExecuteOptions) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "EventExecuteOptions struct{}"
	}

	return strings.Join([]string{"EventExecuteOptions", string(data)}, " ")
}

type EventExecuteOptionsExecutor struct {
	value string
}

type EventExecuteOptionsExecutorEnum struct {
	INTERNAL EventExecuteOptionsExecutor
	EXTERNAL EventExecuteOptionsExecutor
}

func GetEventExecuteOptionsExecutorEnum() EventExecuteOptionsExecutorEnum {
	return EventExecuteOptionsExecutorEnum{
		INTERNAL: EventExecuteOptionsExecutor{
			value: "internal",
		},
		EXTERNAL: EventExecuteOptionsExecutor{
			value: "external",
		},
	}
}

func (c EventExecuteOptionsExecutor) Value() string {
	return c.value
}

func (c EventExecuteOptionsExecutor) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *EventExecuteOptionsExecutor) UnmarshalJSON(b []byte) error {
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
