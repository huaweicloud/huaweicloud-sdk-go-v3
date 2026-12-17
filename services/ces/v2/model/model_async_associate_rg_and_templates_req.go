package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

type AsyncAssociateRgAndTemplatesReq struct {

	// **参数解释**： 告警模板编号列表。 **约束限制**： 所包含的告警模板编号数量为0到100。当ID列表为空时，将删除该资源分组已关联的告警模板所创建的告警规则。
	TemplateIds []string `json:"template_ids"`

	// **参数解释**： 是否开启告警通知。   **约束限制**： 若notification_enabled为true，对应的alarm_notifications、ok_notifications至少有一个不能为空。若notification_enabled为false，对应的alarm_notifications、ok_notifications都为空。  **取值范围**： - true：开启。 - false：关闭。 **默认取值**： true
	NotificationEnabled bool `json:"notification_enabled"`

	// **参数解释**： 告警触发通知列表。 **约束限制**： 列表对象个数为0到10。
	AlarmNotifications *[]Notification `json:"alarm_notifications,omitempty"`

	// **参数解释**： 告警恢复通知列表。 **约束限制**： 列表对象个数为0到10。
	OkNotifications *[]Notification `json:"ok_notifications,omitempty"`

	// **参数解释**： 告警通知开启时间，如：00:00。 **约束限制**： 当notification_enabled字段为true时，该字段必填。 **取值范围**： 只能包含数字、“:”，长度为1到64个字符。           **默认取值**： 不涉及。
	NotificationBeginTime *string `json:"notification_begin_time,omitempty"`

	// **参数解释**： 告警通知关闭时间。如 08:00  **约束限制**： 当notification_enabled字段为true时，该字段必填。 **取值范围**： 只能包含数字、“:”，长度为1到64个字符。           **默认取值**： 不涉及。
	NotificationEndTime *string `json:"notification_end_time,omitempty"`

	// **参数解释**： 时区，形如：\"GMT-08:00\"、\"GMT+08:00\"、\"GMT+0:00\"。    **约束限制**： 不涉及。 **取值范围**： 长度为1到16个字符。           **默认取值**： 不涉及。
	EffectiveTimezone *string `json:"effective_timezone,omitempty"`

	// **参数解释**： 企业项目ID。如何查询企业项目ID，请参考[[获取企业项目ID](https://support.huaweicloud.com/api-ces/ces_03_0061.html)](tag:hc)[[获取企业项目ID](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0061.html)](tag:hk)[[获取企业项目ID](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0061.html)](tag:hws_eu)[[获取企业项目ID](ces_03_0061.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。     **约束限制**： 不涉及。 **取值范围**： 只能包含小写字母、数字、“-”。0 代表默认企业项目ID。 **默认取值**： 不涉及。
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`

	// **参数解释**： 通知方式。 **约束限制**： 不涉及。 **取值范围**： - NOTIFICATION_GROUP: 联系组 - TOPIC_SUBSCRIPTION: 主题订阅 - NOTIFICATION_POLICY: 通知策略 **默认取值**： 不涉及。
	NotificationManner *AsyncAssociateRgAndTemplatesReqNotificationManner `json:"notification_manner,omitempty"`

	// **参数解释**： 关联的通知策略ID列表。 **约束限制**： 列表策略ID数量为0到20。
	NotificationPolicyIds *[]string `json:"notification_policy_ids,omitempty"`

	// **参数解释**： 告警通知模板列表 **约束限制**： 包含的告警通知模板数量为0到10。
	NoticeTypeNotificationTemplateList *[]NoticeTypeNotificationTemplateList `json:"notice_type_notification_template_list,omitempty"`
}

func (o AsyncAssociateRgAndTemplatesReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AsyncAssociateRgAndTemplatesReq struct{}"
	}

	return strings.Join([]string{"AsyncAssociateRgAndTemplatesReq", string(data)}, " ")
}

type AsyncAssociateRgAndTemplatesReqNotificationManner struct {
	value string
}

type AsyncAssociateRgAndTemplatesReqNotificationMannerEnum struct {
	NOTIFICATION_GROUP  AsyncAssociateRgAndTemplatesReqNotificationManner
	TOPIC_SUBSCRIPTION  AsyncAssociateRgAndTemplatesReqNotificationManner
	NOTIFICATION_POLICY AsyncAssociateRgAndTemplatesReqNotificationManner
}

func GetAsyncAssociateRgAndTemplatesReqNotificationMannerEnum() AsyncAssociateRgAndTemplatesReqNotificationMannerEnum {
	return AsyncAssociateRgAndTemplatesReqNotificationMannerEnum{
		NOTIFICATION_GROUP: AsyncAssociateRgAndTemplatesReqNotificationManner{
			value: "NOTIFICATION_GROUP",
		},
		TOPIC_SUBSCRIPTION: AsyncAssociateRgAndTemplatesReqNotificationManner{
			value: "TOPIC_SUBSCRIPTION",
		},
		NOTIFICATION_POLICY: AsyncAssociateRgAndTemplatesReqNotificationManner{
			value: "NOTIFICATION_POLICY",
		},
	}
}

func (c AsyncAssociateRgAndTemplatesReqNotificationManner) Value() string {
	return c.value
}

func (c AsyncAssociateRgAndTemplatesReqNotificationManner) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *AsyncAssociateRgAndTemplatesReqNotificationManner) UnmarshalJSON(b []byte) error {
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
