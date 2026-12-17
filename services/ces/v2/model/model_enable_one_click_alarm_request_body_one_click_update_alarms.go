package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

type EnableOneClickAlarmRequestBodyOneClickUpdateAlarms struct {

	// **参数解释**： 告警规则ID，通过[[查询告警规则列表（推荐）](https://support.huaweicloud.com/api-ces/ListAlarmRules.html)](tag:hc)[[查询告警规则列表（推荐）](https://support.huaweicloud.com/intl/zh-cn/api-ces/ListAlarmRules.html)](tag:hk)[[查询告警规则列表（推荐）](https://support.huaweicloud.com/eu/api-ces/ListAlarmRules.html)](tag:hws_eu)[[查询告警规则列表（推荐）](ListAlarmRules.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)接口获取告警规则ID。 **约束限制**： 不涉及。 **取值范围**： 以al开头，只能由大写字母、小写字母、数字组成，长度为24个字符。 **默认取值**： 不涉及。
	AlarmId *string `json:"alarm_id,omitempty"`

	// **参数解释**： 此字段**已废弃**。告警规则名称。      **约束限制**： 不涉及。 **取值范围**： 只能包含0-9/a-z/A-Z/_/-或汉字，长度1到128个字符。           **默认取值**： 不涉及。
	Name *string `json:"name,omitempty"`

	// **参数解释**： 此字段**已废弃**。告警规则描述信息。     **约束限制**： 不涉及。 **取值范围**： 长度为0到256个字符。        **默认取值**： 不涉及。
	Description *string `json:"description,omitempty"`

	// **参数解释**： 查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。 **约束限制**： 不涉及。 **取值范围**： 格式为service.item，如SYS.ECS（弹性云服务器）；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在0到32个字符之间。 **默认取值**： 不涉及。
	Namespace *string `json:"namespace,omitempty"`

	// **参数解释**： 告警策略。 **约束限制**： 对象数量为1到100。
	Policies *[]PolicyInOneClickAlarm `json:"policies,omitempty"`

	// **参数解释**： 此字段**已废弃**。资源列表，关联资源需要使用查询告警规则资源接口获取。 **约束限制**： 对象数量为1到1000。
	Resources *[][]Dimension `json:"resources,omitempty"`

	// **参数解释**： 此字段**已废弃**。告警规则类型. **约束限制**： 不涉及。 **取值范围**： - ALL_INSTANCE：全部资源指标告警。 - RESOURCE_GROUP：资源分组指标告警。 - MULTI_INSTANCE：指定资源指标告警。 - EVENT.SYS：系统事件告警。 - EVENT.CUSTOM：自定义事件告警。 - DNSHealthCheck：健康检查告警。 **默认取值**： 不涉及。
	Type *EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsType `json:"type,omitempty"`

	// **参数解释**： 是否开启告警规则。     **约束限制**： 不涉及。 **取值范围**： 布尔值。 - true:开启。 - false:关闭。 **默认取值**： false
	Enabled *bool `json:"enabled,omitempty"`

	// **参数解释**： 是否开启告警通知。   **约束限制**： 若notification_enabled为true，对应的alarm_notifications、ok_notifications至少有一个不能为空。若notification_enabled为false，对应的alarm_notifications、ok_notifications都为空。  **取值范围**： - true：开启。 - false：关闭。 **默认取值**： true
	NotificationEnabled *bool `json:"notification_enabled,omitempty"`

	// **参数解释**： 触发告警时，联系组/主题订阅的信息。 **约束限制**： 包含的通知信息的数量最多为10个，最少为0个，当notification_enabled字段为true时，该字段和ok_notifications至少其中一个字段不为0个。
	AlarmNotifications *[]Notification `json:"alarm_notifications,omitempty"`

	// **参数解释**： 告警恢复时，联系组/主题订阅的信息。 **约束限制**： 包含的通知信息的数量最多为10个，最少为0个，当notification_enabled字段为true时，该字段和alarm_notifications至少其中一个字段不为0个。
	OkNotifications *[]Notification `json:"ok_notifications,omitempty"`

	// **参数解释**： 告警通知开启时间，如：00:00。 **约束限制**： 当notification_enabled字段为true时，该字段必填。 **取值范围**： 只能包含数字、“:”，长度为1到64个字符。           **默认取值**： 不涉及。
	NotificationBeginTime *string `json:"notification_begin_time,omitempty"`

	// **参数解释**： 告警通知关闭时间。如 08:00  **约束限制**： 当notification_enabled字段为true时，该字段必填。 **取值范围**： 只能包含数字、“:”，长度为1到64个字符。           **默认取值**： 不涉及。
	NotificationEndTime *string `json:"notification_end_time,omitempty"`

	// **参数解释**： 此字段**已废弃**。通知方式。一键告警是否开启告警通知，以外层notification_manner参数为准，内层字段废弃。 **约束限制**： 不涉及。 **取值范围**： - NOTIFICATION_POLICY：通知策略 - NOTIFICATION_GROUP：联系组 - TOPIC_SUBSCRIPTION：主题订阅     **默认取值**： 不涉及。
	NotificationManner *EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsNotificationManner `json:"notification_manner,omitempty"`

	// **参数解释**： 此字段**已废弃**。关联的通知策略ID列表。一键告警是否开启告警通知，以外层notification_policy_ids参数为准，内层字段废弃。 **约束限制**： 列表长度为0到20个策略ID。
	NotificationPolicyIds *[]string `json:"notification_policy_ids,omitempty"`
}

func (o EnableOneClickAlarmRequestBodyOneClickUpdateAlarms) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "EnableOneClickAlarmRequestBodyOneClickUpdateAlarms struct{}"
	}

	return strings.Join([]string{"EnableOneClickAlarmRequestBodyOneClickUpdateAlarms", string(data)}, " ")
}

type EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsType struct {
	value string
}

type EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsTypeEnum struct {
	EVENT_SYS        EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsType
	EVENT_CUSTOM     EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsType
	DNS_HEALTH_CHECK EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsType
	RESOURCE_GROUP   EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsType
	MULTI_INSTANCE   EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsType
	ALL_INSTANCE     EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsType
}

func GetEnableOneClickAlarmRequestBodyOneClickUpdateAlarmsTypeEnum() EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsTypeEnum {
	return EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsTypeEnum{
		EVENT_SYS: EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsType{
			value: "EVENT.SYS",
		},
		EVENT_CUSTOM: EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsType{
			value: "EVENT.CUSTOM",
		},
		DNS_HEALTH_CHECK: EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsType{
			value: "DNSHealthCheck",
		},
		RESOURCE_GROUP: EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsType{
			value: "RESOURCE_GROUP",
		},
		MULTI_INSTANCE: EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsType{
			value: "MULTI_INSTANCE",
		},
		ALL_INSTANCE: EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsType{
			value: "ALL_INSTANCE",
		},
	}
}

func (c EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsType) Value() string {
	return c.value
}

func (c EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsType) UnmarshalJSON(b []byte) error {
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

type EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsNotificationManner struct {
	value string
}

type EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsNotificationMannerEnum struct {
	NOTIFICATION_POLICY EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsNotificationManner
	NOTIFICATION_GROUP  EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsNotificationManner
	TOPIC_SUBSCRIPTION  EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsNotificationManner
}

func GetEnableOneClickAlarmRequestBodyOneClickUpdateAlarmsNotificationMannerEnum() EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsNotificationMannerEnum {
	return EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsNotificationMannerEnum{
		NOTIFICATION_POLICY: EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsNotificationManner{
			value: "NOTIFICATION_POLICY",
		},
		NOTIFICATION_GROUP: EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsNotificationManner{
			value: "NOTIFICATION_GROUP",
		},
		TOPIC_SUBSCRIPTION: EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsNotificationManner{
			value: "TOPIC_SUBSCRIPTION",
		},
	}
}

func (c EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsNotificationManner) Value() string {
	return c.value
}

func (c EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsNotificationManner) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *EnableOneClickAlarmRequestBodyOneClickUpdateAlarmsNotificationManner) UnmarshalJSON(b []byte) error {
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
