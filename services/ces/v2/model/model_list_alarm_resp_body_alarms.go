package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

type ListAlarmRespBodyAlarms struct {

	// **参数解释**： 告警规则id。如 al260110T163723S8DUtBVrM **取值范围**： 以al开头，只能由大写字母、小写字母、数字组成，长度为24个字符。
	AlarmId *string `json:"alarm_id,omitempty"`

	// **参数解释**： 告警规则名称。     **取值范围**： 只能包含0-9/a-z/A-Z/_/-或汉字，长度1到128个字符。
	Name *string `json:"name,omitempty"`

	// **参数解释**： 告警规则描述信息。     **取值范围**： 长度为0到256个字符。
	Description *string `json:"description,omitempty"`

	// **参数解释**： 查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。    **取值范围**： 格式为service.item，如SYS.ECS（弹性云服务器）；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度为0到32个字符。
	Namespace *string `json:"namespace,omitempty"`

	// **参数解释**： 告警策略 **取值范围**： 最多包含100个策略。
	Policies *[]PolicyResp `json:"policies,omitempty"`

	// **参数解释**： 资源列表，关联资源需要使用[[查询告警规则资源列表](https://support.huaweicloud.com/api-ces/ListAlarmRuleResources.html)](tag:hc)[[查询告警规则资源列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ListAlarmRuleResources.html)](tag:hk)[[查询告警规则资源列表](https://support.huaweicloud.com/eu/en-us/api-ces/ListAlarmRuleResources.html)](tag:hws_eu)[[查询告警规则资源列表](ListAlarmRuleResources.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)获取。 **取值范围**： 最多支持3000个资源。
	Resources *[]ResourcesInListResp `json:"resources,omitempty"`

	Type *AlarmTypeResp `json:"type,omitempty"`

	RuleType *RuleTypeResp `json:"rule_type,omitempty"`

	// **参数解释**： 是否开启告警规则。 **取值范围**： 布尔值。 - true:开启。 - false:关闭。
	Enabled *bool `json:"enabled,omitempty"`

	// **参数解释**： 指标无数据上报时无数据处理方法，是否忽略数据不足状态的告警（废弃字段，请使用新参数no_data_processing_mode）。 **取值范围**： - true：忽略，不产生无数据告警。 - false：不忽略，产生无数据告警。
	IgnoreInsufficientData *bool `json:"ignore_insufficient_data,omitempty"`

	NoDataProcessingMode *NoDataProcessingMode `json:"no_data_processing_mode,omitempty"`

	// **参数解释**： 是否开启告警通知。     **取值范围**： 布尔值。 - true:开启。 - false:关闭。
	NotificationEnabled *bool `json:"notification_enabled,omitempty"`

	// **参数解释**： 触发告警时，联系组/主题订阅的信息。
	AlarmNotifications *[]NotificationResp `json:"alarm_notifications,omitempty"`

	// **参数解释**： 告警恢复时，联系组/主题订阅的信息。
	OkNotifications *[]NotificationResp `json:"ok_notifications,omitempty"`

	// **参数解释**： 告警通知开启时间，如：00:00。 **取值范围**： 只能包含数字、“:”，长度为1到64个字符。
	NotificationBeginTime *string `json:"notification_begin_time,omitempty"`

	// **参数解释**： 告警通知关闭时间。如 08:00   **取值范围**： 只能包含数字、“:”，长度为1到64个字符。
	NotificationEndTime *string `json:"notification_end_time,omitempty"`

	// **参数解释**： 时区，形如：\"GMT-08:00\"、\"GMT+08:00\"、\"GMT+0:00\"。    **取值范围**： 长度为1到16个字符。
	EffectiveTimezone *string `json:"effective_timezone,omitempty"`

	// **参数解释**： 企业项目ID。如何查询企业项目ID，请参考[[获取企业项目ID](https://support.huaweicloud.com/api-ces/ces_03_0061.html)](tag:hc)[[获取企业项目ID](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0061.html)](tag:hk)[[获取企业项目ID](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0061.html)](tag:hws_eu)[[获取企业项目ID](ces_03_0061.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。     **取值范围**： 只能包含小写字母、数字、“-”。0 代表默认企业项目ID。
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`

	// **参数解释**： 告警规则关联告警模板ID     **取值范围**： 以at开头，只包含字母、数字，长度为2到64个字符。
	AlarmTemplateId *string `json:"alarm_template_id,omitempty"`

	// **参数解释**： 一般由\"服务命名空间,服务首层维度名称\"组成，如\"SYS.ECS,instance_id\"。 **取值范围**： 长度为0到128个字符。
	ProductName *string `json:"product_name,omitempty"`

	// **参数解释**： 资源层级。 **取值范围**： - product：云产品。 - dimension：子维度。
	ResourceLevel *ListAlarmRespBodyAlarmsResourceLevel `json:"resource_level,omitempty"`

	// **参数解释**： 租户标签列表 **取值范围**： 最多支持20个标签。
	Tags *[]ResourceTagResp `json:"tags,omitempty"`

	CompositeOperator *CompositeOperator `json:"composite_operator,omitempty"`

	// **参数解释**： 排除资源列表。 **取值范围**: 默认支持100个资源，可通过[[配额申请](https://support.huaweicloud.com/usermanual-ces/zh-cn_topic_0154940152.html)](tag:hc)[[配额申请](https://support.huaweicloud.com/intl/zh-cn/usermanual-ces/zh-cn_topic_0154940152.html)](tag:hk)[[配额申请](https://support.huaweicloud.com/eu/usermanual-ces/en-us_topic_0154940152.html)](tag:hws_eu)[《云监控服务用户指南》中“配额管理”章节](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)增加配额。
	MaskedResources *[]OpenMaskedResourceResp `json:"masked_resources,omitempty"`
}

func (o ListAlarmRespBodyAlarms) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListAlarmRespBodyAlarms struct{}"
	}

	return strings.Join([]string{"ListAlarmRespBodyAlarms", string(data)}, " ")
}

type ListAlarmRespBodyAlarmsResourceLevel struct {
	value string
}

type ListAlarmRespBodyAlarmsResourceLevelEnum struct {
	PRODUCT   ListAlarmRespBodyAlarmsResourceLevel
	DIMENSION ListAlarmRespBodyAlarmsResourceLevel
}

func GetListAlarmRespBodyAlarmsResourceLevelEnum() ListAlarmRespBodyAlarmsResourceLevelEnum {
	return ListAlarmRespBodyAlarmsResourceLevelEnum{
		PRODUCT: ListAlarmRespBodyAlarmsResourceLevel{
			value: "product",
		},
		DIMENSION: ListAlarmRespBodyAlarmsResourceLevel{
			value: "dimension",
		},
	}
}

func (c ListAlarmRespBodyAlarmsResourceLevel) Value() string {
	return c.value
}

func (c ListAlarmRespBodyAlarmsResourceLevel) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListAlarmRespBodyAlarmsResourceLevel) UnmarshalJSON(b []byte) error {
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
