package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

type EnableOneClickAlarmRequestBody struct {

	// **参数解释**： 一键告警ID，通过[[查询一键告警列表](https://support.huaweicloud.com/api-ces/ListOneClickAlarms.html)](tag:hc)[[查询一键告警列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ListOneClickAlarms.html)](tag:hk)[[查询一键告警列表](https://support.huaweicloud.com/eu/api-ces/ListOneClickAlarms.html)](tag:hws_eu)[[查询一键告警列表](ListOneClickAlarms.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)接口获取一键告警ID。 **约束限制**： 不涉及。 **取值范围**： 只能为字母或者数字，字符长度为1到64。 **默认取值**： 不涉及。
	OneClickAlarmId string `json:"one_click_alarm_id"`

	DimensionNames *DimensionNames `json:"dimension_names"`

	// **参数解释**： 是否开启告警通知。   **约束限制**： 若notification_enabled为true，对应的alarm_notifications、ok_notifications至少有一个不能为空。若notification_enabled为false，对应的alarm_notifications、ok_notifications都为空。  **取值范围**： - true：开启。 - false：关闭。 **默认取值**： true
	NotificationEnabled bool `json:"notification_enabled"`

	// **参数解释**： 触发告警时，联系组/主题订阅的信息。 **约束限制**： 包含的通知信息的数量最多为10个，最少为0个，当notification_enabled字段为true时，该字段和ok_notifications至少其中一个字段不为0个。
	AlarmNotifications *[]Notification `json:"alarm_notifications,omitempty"`

	// **参数解释**： 告警恢复时，联系组/主题订阅的信息。 **约束限制**： 包含的通知信息的数量最多为10个，最少为0个，当notification_enabled字段为true时，该字段和alarm_notifications至少其中一个字段不为0个。
	OkNotifications *[]Notification `json:"ok_notifications,omitempty"`

	// **参数解释**： 告警通知开启时间，如：00:00。 **约束限制**： 当notification_enabled字段为true时，该字段必填。 **取值范围**： 只能包含数字、“:”，长度为1到64个字符。           **默认取值**： 不涉及。
	NotificationBeginTime *string `json:"notification_begin_time,omitempty"`

	// **参数解释**： 告警通知关闭时间。如 08:00  **约束限制**： 当notification_enabled字段为true时，该字段必填。 **取值范围**： 只能包含数字、“:”，长度为1到64个字符。           **默认取值**： 不涉及。
	NotificationEndTime *string `json:"notification_end_time,omitempty"`

	// **参数解释**： 时区，形如：\"GMT-08:00\"、\"GMT+08:00\"、\"GMT+0:00\"。    **约束限制**： 不涉及。 **取值范围**： 长度为1到16个字符。           **默认取值**： 不涉及。
	EffectiveTimezone *string `json:"effective_timezone,omitempty"`

	// **参数解释**： 告警的通知方式。 **约束限制**： 当通知方式为联系组/主题订阅时，notification_manner为空。当通知方式为NOTIFICATION_POLICY（通知策略）时，notification_policy_ids必填。 **取值范围**： - NOTIFICATION_GROUP: （**已废弃**）联系组 - TOPIC_SUBSCRIPTION: （**已废弃**）主题订阅 - NOTIFICATION_POLICY：通知策略 **默认取值**： 不涉及
	NotificationManner *EnableOneClickAlarmRequestBodyNotificationManner `json:"notification_manner,omitempty"`

	// **参数解释**： 关联的通知策略ID列表。 **约束限制**： 包含的通知策略ID最多为20个，最少可以不填。对应的notification_manner为NOTIFICATION_POLICY，且notification_enabled为true。
	NotificationPolicyIds *[]string `json:"notification_policy_ids,omitempty"`

	// **参数解释**： 是否以系统一键告警规则重置创建。 **约束限制**： 当one_click_alarm_id为系统一键告警ID时，不会修改任何东西。当one_click_alarm_id为自定义一键告警ID时，如果一键告警处于关闭状态，则会删除该一键告警。如果处于开启状态，则会恢复一键告警的所有状态，之前的修改都不会保留。 **取值范围**： - true: 一键告警规则重置创建 - false: 一键告警规则不重置创建 **默认取值**： 不涉及。
	IsReset *bool `json:"is_reset,omitempty"`

	// **参数解释**： 以系统一键告警ID开启一键告警时可选择需要开启的一键告警规则ID，默认为该服务下的所有一键告警规则ID。以自定义一键告警ID修改时，为修改的告警规则ID，否则告警规则不开启。 **约束限制**： 数组元素个数0到50。
	EnabledAlarmIds *[]string `json:"enabled_alarm_ids,omitempty"`

	// **参数解释**： 需要同时修改告警策略时传递的参数。 **约束限制**： 不涉及。
	OneClickUpdateAlarms *[]EnableOneClickAlarmRequestBodyOneClickUpdateAlarms `json:"one_click_update_alarms,omitempty"`
}

func (o EnableOneClickAlarmRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "EnableOneClickAlarmRequestBody struct{}"
	}

	return strings.Join([]string{"EnableOneClickAlarmRequestBody", string(data)}, " ")
}

type EnableOneClickAlarmRequestBodyNotificationManner struct {
	value string
}

type EnableOneClickAlarmRequestBodyNotificationMannerEnum struct {
	NOTIFICATION_GROUP  EnableOneClickAlarmRequestBodyNotificationManner
	TOPIC_SUBSCRIPTION  EnableOneClickAlarmRequestBodyNotificationManner
	NOTIFICATION_POLICY EnableOneClickAlarmRequestBodyNotificationManner
}

func GetEnableOneClickAlarmRequestBodyNotificationMannerEnum() EnableOneClickAlarmRequestBodyNotificationMannerEnum {
	return EnableOneClickAlarmRequestBodyNotificationMannerEnum{
		NOTIFICATION_GROUP: EnableOneClickAlarmRequestBodyNotificationManner{
			value: "NOTIFICATION_GROUP",
		},
		TOPIC_SUBSCRIPTION: EnableOneClickAlarmRequestBodyNotificationManner{
			value: "TOPIC_SUBSCRIPTION",
		},
		NOTIFICATION_POLICY: EnableOneClickAlarmRequestBodyNotificationManner{
			value: "NOTIFICATION_POLICY",
		},
	}
}

func (c EnableOneClickAlarmRequestBodyNotificationManner) Value() string {
	return c.value
}

func (c EnableOneClickAlarmRequestBodyNotificationManner) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *EnableOneClickAlarmRequestBodyNotificationManner) UnmarshalJSON(b []byte) error {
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
