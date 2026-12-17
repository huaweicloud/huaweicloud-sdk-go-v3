package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListEventDetailRequest Request Object
type ListEventDetailRequest struct {

	// **参数解释**： 事件名称，输入自定义事件名称，或输入系统事件的事件ID。例如弹性云服务器的系统事件删除虚拟机，对应的event_name为deleteServer。各云服务支持的系统事件请参阅事件监控支持的事件说明[[支持事件的服务列表](https://support.huaweicloud.com/api-ces/ces_01_0054.html)](tag:hc)[[支持事件的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_01_0054.html)](tag:hk)[[支持事件的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_01_0054.html)](tag:hws_eu)[[支持事件的服务列表](ces_01_0054.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。 **约束限制**： 不涉及 **取值范围**： 长度为1~64个字符。 **默认取值**： 不涉及
	EventName string `json:"event_name"`

	// **参数解释**： 事件类型。 **约束限制**： 不涉及 **取值范围**： - EVENT.SYS：系统事件。 - EVENT.CUSTOM：自定义事件。 **默认取值**： 不涉及
	EventType ListEventDetailRequestEventType `json:"event_type"`

	// **参数解释**： 事件子类。 **约束限制**： 当事件类型为系统事件时，参数值为SUB_EVENT.OPS或SUB_EVENT.PLAN。 当事件类型为自定义事件时，参数值为SUB_EVENT.CUSTOM。 **取值范围**： - SUB_EVENT.OPS: 运维事件 - SUB_EVENT.PLAN: 计划事件 - SUB_EVENT.CUSTOM: 自定义事件 **默认取值**： 不涉及
	SubEventType *ListEventDetailRequestSubEventType `json:"sub_event_type,omitempty"`

	// **参数解释**： 事件来源。 如果是自定义事件，参数值格式为service.item，如SYS.ECS（弹性云服务器），用户根据需要自行配置，中间使用“.”符号隔开。 如果是系统事件，事件来源为云服务的命名空间，各云服务的命名空间请参阅事件监控支持的事件说明[[支持事件的服务列表](https://support.huaweicloud.com/api-ces/ces_01_0054.html)](tag:hc)[[支持事件的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_01_0054.html)](tag:hk)[[支持事件的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_01_0054.html)](tag:hws_eu)[[支持事件的服务列表](ces_01_0054.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。 **约束限制**： 不涉及 **取值范围**： 长度为[0,32]个字符。 正则匹配：以字母开头，中间有一个点，包含字母、数字、下划线的字符串。 **默认取值**： 不涉及
	EventSource *string `json:"event_source,omitempty"`

	// **参数解释**： 事件的严重级别，用于标识事件的严重程度。 **约束限制**： 不涉及 **取值范围**： - Critical: 紧急 - Major: 重要 - Minor: 次要 - Info: 提示 **默认取值**： 不涉及
	EventLevel *ListEventDetailRequestEventLevel `json:"event_level,omitempty"`

	// **参数解释**： 上报事件监控数据时用户的名称，也可为projectID。 **约束限制**： 不涉及 **取值范围**： 长度为[0,64]个字符。 正则匹配：由零个或多个字母、数字、下划线、横线、斜杠、空格、@ 符号或点号组成的字符串。 **默认取值**： 不涉及
	EventUser *string `json:"event_user,omitempty"`

	// **参数解释**： 事件的发生状态，用于标识事件影响程度。 **约束限制**： 不涉及 **取值范围**： - normal: 正常 - warning: 警告 - incident: 故障 **默认取值**： 不涉及
	EventState *ListEventDetailRequestEventState `json:"event_state,omitempty"`

	// **参数解释**： 查询数据起始时间，UNIX时间戳，单位毫秒。例如：1605952700911。 **约束限制**： 不涉及 **取值范围**： 毫秒级时间戳，范围为[0,9999999999999] **默认取值**： 不涉及
	From *int64 `json:"from,omitempty"`

	// **参数解释**： 查询数据截止时间，UNIX时间戳，单位毫秒。 **约束限制**： 其中from必须小于to。 **取值范围**： 毫秒级时间戳，范围为[0,9999999999999] **默认取值**： 不涉及
	To *int64 `json:"to,omitempty"`

	// **参数解释**： 分页起始值。 **约束限制**： 不涉及 **取值范围**： 不涉及 **默认取值**： 0
	Start *int64 `json:"start,omitempty"`

	// **参数解释**： 单次查询的条数限制，用于限制结果数据条数。 **约束限制**： 不涉及 **取值范围**： 大小为1~100的整数 **默认取值**： 100
	Limit *int32 `json:"limit,omitempty"`
}

func (o ListEventDetailRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListEventDetailRequest struct{}"
	}

	return strings.Join([]string{"ListEventDetailRequest", string(data)}, " ")
}

type ListEventDetailRequestEventType struct {
	value string
}

type ListEventDetailRequestEventTypeEnum struct {
	EVENT_SYS    ListEventDetailRequestEventType
	EVENT_CUSTOM ListEventDetailRequestEventType
}

func GetListEventDetailRequestEventTypeEnum() ListEventDetailRequestEventTypeEnum {
	return ListEventDetailRequestEventTypeEnum{
		EVENT_SYS: ListEventDetailRequestEventType{
			value: "EVENT.SYS",
		},
		EVENT_CUSTOM: ListEventDetailRequestEventType{
			value: "EVENT.CUSTOM",
		},
	}
}

func (c ListEventDetailRequestEventType) Value() string {
	return c.value
}

func (c ListEventDetailRequestEventType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListEventDetailRequestEventType) UnmarshalJSON(b []byte) error {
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

type ListEventDetailRequestSubEventType struct {
	value string
}

type ListEventDetailRequestSubEventTypeEnum struct {
	SUB_EVENT_OPS    ListEventDetailRequestSubEventType
	SUB_EVENT_PLAN   ListEventDetailRequestSubEventType
	SUB_EVENT_CUSTOM ListEventDetailRequestSubEventType
}

func GetListEventDetailRequestSubEventTypeEnum() ListEventDetailRequestSubEventTypeEnum {
	return ListEventDetailRequestSubEventTypeEnum{
		SUB_EVENT_OPS: ListEventDetailRequestSubEventType{
			value: "SUB_EVENT.OPS",
		},
		SUB_EVENT_PLAN: ListEventDetailRequestSubEventType{
			value: "SUB_EVENT.PLAN",
		},
		SUB_EVENT_CUSTOM: ListEventDetailRequestSubEventType{
			value: "SUB_EVENT.CUSTOM",
		},
	}
}

func (c ListEventDetailRequestSubEventType) Value() string {
	return c.value
}

func (c ListEventDetailRequestSubEventType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListEventDetailRequestSubEventType) UnmarshalJSON(b []byte) error {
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

type ListEventDetailRequestEventLevel struct {
	value string
}

type ListEventDetailRequestEventLevelEnum struct {
	CRITICAL ListEventDetailRequestEventLevel
	MAJOR    ListEventDetailRequestEventLevel
	INFO     ListEventDetailRequestEventLevel
	MINOR    ListEventDetailRequestEventLevel
}

func GetListEventDetailRequestEventLevelEnum() ListEventDetailRequestEventLevelEnum {
	return ListEventDetailRequestEventLevelEnum{
		CRITICAL: ListEventDetailRequestEventLevel{
			value: "Critical",
		},
		MAJOR: ListEventDetailRequestEventLevel{
			value: "Major",
		},
		INFO: ListEventDetailRequestEventLevel{
			value: "Info",
		},
		MINOR: ListEventDetailRequestEventLevel{
			value: "Minor",
		},
	}
}

func (c ListEventDetailRequestEventLevel) Value() string {
	return c.value
}

func (c ListEventDetailRequestEventLevel) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListEventDetailRequestEventLevel) UnmarshalJSON(b []byte) error {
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

type ListEventDetailRequestEventState struct {
	value string
}

type ListEventDetailRequestEventStateEnum struct {
	NORMAL   ListEventDetailRequestEventState
	WARNING  ListEventDetailRequestEventState
	INCIDENT ListEventDetailRequestEventState
}

func GetListEventDetailRequestEventStateEnum() ListEventDetailRequestEventStateEnum {
	return ListEventDetailRequestEventStateEnum{
		NORMAL: ListEventDetailRequestEventState{
			value: "normal",
		},
		WARNING: ListEventDetailRequestEventState{
			value: "warning",
		},
		INCIDENT: ListEventDetailRequestEventState{
			value: "incident",
		},
	}
}

func (c ListEventDetailRequestEventState) Value() string {
	return c.value
}

func (c ListEventDetailRequestEventState) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListEventDetailRequestEventState) UnmarshalJSON(b []byte) error {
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
