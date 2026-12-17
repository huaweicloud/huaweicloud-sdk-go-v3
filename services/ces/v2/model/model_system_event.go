package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// SystemEvent **参数解释**： 云服务事件列表条目，包含云服务系统事件的详细信息。
type SystemEvent struct {

	// **参数解释**： 事件所属的命名空间，用于标识云服务类型。 **取值范围**： 字符串类型，长度为3-32个字符。
	Namespace *string `json:"namespace,omitempty"`

	// **参数解释**： 事件的名称，标识具体的事件类型。 **取值范围**： 字符串类型，长度为1-128个字符。
	EventName *string `json:"event_name,omitempty"`

	// **参数解释**： 事件的类别，系统事件。 **取值范围**： - EVENT.SYS：系统事件
	EventType *SystemEventEventType `json:"event_type,omitempty"`

	I18n *SystemEventI18n `json:"i18n,omitempty"`
}

func (o SystemEvent) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SystemEvent struct{}"
	}

	return strings.Join([]string{"SystemEvent", string(data)}, " ")
}

type SystemEventEventType struct {
	value string
}

type SystemEventEventTypeEnum struct {
	EVENT_SYS SystemEventEventType
}

func GetSystemEventEventTypeEnum() SystemEventEventTypeEnum {
	return SystemEventEventTypeEnum{
		EVENT_SYS: SystemEventEventType{
			value: "EVENT.SYS",
		},
	}
}

func (c SystemEventEventType) Value() string {
	return c.value
}

func (c SystemEventEventType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *SystemEventEventType) UnmarshalJSON(b []byte) error {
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
