package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListEventsRequest Request Object
type ListEventsRequest struct {

	// **参数解释**： 事件类型 **约束限制**： 不涉及 **取值范围**： - EVENT.SYS 系统事件 - EVENT.CUSTOM 自定义事件 **默认取值**： 不涉及
	EventType *ListEventsRequestEventType `json:"event_type,omitempty"`

	// **参数解释**： 事件子类型 **约束限制**： 当事件类型为系统事件时，参数值为SUB_EVENT.OPS或SUB_EVENT.PLAN。 当事件类型为自定义事件时，参数值为SUB_EVENT.CUSTOM。 **取值范围**： - SUB_EVENT.OPS：运维事件 - SUB_EVENT.PLAN：计划事件 - SUB_EVENT.CUSTOM：自定义事件 **默认取值**： 不涉及
	SubEventType *ListEventsRequestSubEventType `json:"sub_event_type,omitempty"`

	// **参数解释**： 事件名称，输入自定义事件名称，或输入系统事件的事件ID。例如弹性云服务器的系统事件删除虚拟机，对应的event_name为deleteServer。各云服务支持的系统事件请参阅事件监控支持的事件说明[[支持事件的服务列表](https://support.huaweicloud.com/api-ces/ces_01_0054.html)](tag:hc)[[支持事件的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_01_0054.html)](tag:hk)[[支持事件的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_01_0054.html)](tag:hws_eu)[[支持事件的服务列表](ces_01_0054.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。 **约束限制**： 不涉及 **取值范围**： 必须以字母（大写或小写）开头，后面可以跟零个或多个字母（大写或小写）、数字、下划线（_），长度为1~64个字符。 **默认取值**： 不涉及
	EventName *string `json:"event_name,omitempty"`

	// **参数解释**： 查询数据起始时间，UNIX时间戳，单位毫秒。 例如：当起始时间是2025-01-01 01:00:00时，传入1735664400000。 **约束限制**： 不涉及 **取值范围**： 毫秒级时间戳，范围为[0,9999999999999]。 **默认取值**： 不涉及
	From *int64 `json:"from,omitempty"`

	// **参数解释**： 查询数据截止时间，UNIX时间戳，单位毫秒。 例如：当起始时间是2025-01-01 01:10:00时，传入1735665000000。 **约束限制**： from必须小于to。 **取值范围**： 毫秒级时间戳，范围为[0,9999999999999]。 **默认取值**： 不涉及
	To *int64 `json:"to,omitempty"`

	// **参数解释**： 分页起始值 **约束限制**： 不涉及 **取值范围**： 非负整数 **默认取值**： 0
	Start *string `json:"start,omitempty"`

	// **参数解释**： 单次查询的条数限制 **约束限制**： 不涉及 **取值范围**： 条数限制为1~100 **默认取值**： 100
	Limit *int32 `json:"limit,omitempty"`
}

func (o ListEventsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListEventsRequest struct{}"
	}

	return strings.Join([]string{"ListEventsRequest", string(data)}, " ")
}

type ListEventsRequestEventType struct {
	value string
}

type ListEventsRequestEventTypeEnum struct {
	EVENT_SYS    ListEventsRequestEventType
	EVENT_CUSTOM ListEventsRequestEventType
}

func GetListEventsRequestEventTypeEnum() ListEventsRequestEventTypeEnum {
	return ListEventsRequestEventTypeEnum{
		EVENT_SYS: ListEventsRequestEventType{
			value: "EVENT.SYS",
		},
		EVENT_CUSTOM: ListEventsRequestEventType{
			value: "EVENT.CUSTOM",
		},
	}
}

func (c ListEventsRequestEventType) Value() string {
	return c.value
}

func (c ListEventsRequestEventType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListEventsRequestEventType) UnmarshalJSON(b []byte) error {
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

type ListEventsRequestSubEventType struct {
	value string
}

type ListEventsRequestSubEventTypeEnum struct {
	SUB_EVENT_OPS    ListEventsRequestSubEventType
	SUB_EVENT_PLAN   ListEventsRequestSubEventType
	SUB_EVENT_CUSTOM ListEventsRequestSubEventType
}

func GetListEventsRequestSubEventTypeEnum() ListEventsRequestSubEventTypeEnum {
	return ListEventsRequestSubEventTypeEnum{
		SUB_EVENT_OPS: ListEventsRequestSubEventType{
			value: "SUB_EVENT.OPS",
		},
		SUB_EVENT_PLAN: ListEventsRequestSubEventType{
			value: "SUB_EVENT.PLAN",
		},
		SUB_EVENT_CUSTOM: ListEventsRequestSubEventType{
			value: "SUB_EVENT.CUSTOM",
		},
	}
}

func (c ListEventsRequestSubEventType) Value() string {
	return c.value
}

func (c ListEventsRequestSubEventType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListEventsRequestSubEventType) UnmarshalJSON(b []byte) error {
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
