package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

type Event struct {

	// 事件类型
	Type EventType `json:"type"`

	// 事件状态
	State EventState `json:"state"`

	// 事件计划执行开始时间
	NotBefore *string `json:"not_before,omitempty"`

	// 事件计划执行完成时间
	NotAfter *string `json:"not_after,omitempty"`

	// 事件计划执行开始时间deadline
	NotBeforeDeadline *string `json:"not_before_deadline,omitempty"`

	// 事件描述
	Description string `json:"description"`

	ExecuteOptions *EventExecuteOptions `json:"execute_options,omitempty"`
}

func (o Event) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Event struct{}"
	}

	return strings.Join([]string{"Event", string(data)}, " ")
}

type EventType struct {
	value string
}

type EventTypeEnum struct {
	INSTANCE_REBOOT      EventType
	INSTANCE_STOP        EventType
	INSTANCE_MIGRATE     EventType
	INSTANCE_REDEPLOY    EventType
	INSTANCE_RESIZE      EventType
	LOCALDISK_RECOVERY   EventType
	SYSTEM_MAINTENANCE   EventType
	INSTANCE_LIVEMIGRATE EventType
	INSTANCE_EVACUATE    EventType
	SYSTEM_REBOOT        EventType
}

func GetEventTypeEnum() EventTypeEnum {
	return EventTypeEnum{
		INSTANCE_REBOOT: EventType{
			value: "instance-reboot",
		},
		INSTANCE_STOP: EventType{
			value: "instance-stop",
		},
		INSTANCE_MIGRATE: EventType{
			value: "instance-migrate",
		},
		INSTANCE_REDEPLOY: EventType{
			value: "instance-redeploy",
		},
		INSTANCE_RESIZE: EventType{
			value: "instance-resize",
		},
		LOCALDISK_RECOVERY: EventType{
			value: "localdisk-recovery",
		},
		SYSTEM_MAINTENANCE: EventType{
			value: "system-maintenance",
		},
		INSTANCE_LIVEMIGRATE: EventType{
			value: "instance-livemigrate",
		},
		INSTANCE_EVACUATE: EventType{
			value: "instance-evacuate",
		},
		SYSTEM_REBOOT: EventType{
			value: "system-reboot",
		},
	}
}

func (c EventType) Value() string {
	return c.value
}

func (c EventType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *EventType) UnmarshalJSON(b []byte) error {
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

type EventState struct {
	value string
}

type EventStateEnum struct {
	INQUIRING EventState
	SCHEDULED EventState
	EXECUTING EventState
	COMPLETED EventState
	FAILED    EventState
	CANCELED  EventState
}

func GetEventStateEnum() EventStateEnum {
	return EventStateEnum{
		INQUIRING: EventState{
			value: "inquiring",
		},
		SCHEDULED: EventState{
			value: "scheduled",
		},
		EXECUTING: EventState{
			value: "executing",
		},
		COMPLETED: EventState{
			value: "completed",
		},
		FAILED: EventState{
			value: "failed",
		},
		CANCELED: EventState{
			value: "canceled",
		},
	}
}

func (c EventState) Value() string {
	return c.value
}

func (c EventState) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *EventState) UnmarshalJSON(b []byte) error {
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
