package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// AlarmHistoryItemV2Condition **参数解释**： 告警触发条件。
type AlarmHistoryItemV2Condition struct {

	// **参数解释**： 监控数据的[聚合粒度](tag:hk,hws_eu,ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)[[聚合粒度](https://support.huaweicloud.com/ces_faq/ces_faq_0009.html)](tag:hws)。  **取值范围**： - 0：是默认值，例如事件类告警该字段就用0即可。 - 1：代表指标的原始周期，比如RDS监控指标原始周期是60s，表示该RDS指标按60s周期为一个数据点参与告警计算。 - 300：代表指标按5分钟聚合周期为一个数据点参与告警计算。 - 1200：代表指标按20分钟聚合周期为一个数据点参与告警计算。 - 3600：代表指标按60分钟聚合周期为一个数据点参与告警计算。 - 14400：代表指标按4小时聚合周期为一个数据点参与告警计算。 - 86400：代表指标按1天聚合周期为一个数据点参与告警计算。
	Period *AlarmHistoryItemV2ConditionPeriod `json:"period,omitempty"`

	// **参数解释**： 聚合方式。 **取值范围**： - average：平均值 - variance：方差 - min：最小值 - max：最大值 - sum：求和
	Filter *string `json:"filter,omitempty"`

	// **参数解释**： 阈值符号。 **取值范围**： - \\>：大于 - <：小于 - \\>=：大于等于 - <=：小于等于 - =：等于 - !=：不等于 - cycle_decrease：环比下降 - cycle_increase：环比上升 - cycle_wave：环比波动
	ComparisonOperator *string `json:"comparison_operator,omitempty"`

	// **参数解释**： 告警阈值。具体阈值取值范围请参见附录中各服务监控指标中取值范围，您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。 **取值范围**： 最小值为-1.7976931348623157e+108，最大值为1.7976931348623157e+108。
	Value *float64 `json:"value,omitempty"`

	// **参数解释**： 数据的单位。 **取值范围**： 字符串长度最大为32。
	Unit *string `json:"unit,omitempty"`

	// **参数解释**： 用户在页面中选择的指标单位， 用于后续指标数据回显和计算。字符串最大长度为64。    **约束限制**： 不涉及。 **取值范围**： 长度为0到64个字符。        **默认取值**： 不涉及。
	SelectedUnit *string `json:"selected_unit,omitempty"`

	// **参数解释**： 告警连续触发次数。 **取值范围**： 1到180之间整数。
	Count *int32 `json:"count,omitempty"`

	// **参数解释**： 告警抑制时间（告警周期），单位为秒，对应页面上创建告警规则时告警策略最后一个字段，该字段主要为解决告警频繁的问题。 **取值范围**： - 0：对于指标类告警，0代表告警一次，对于事件类告警，在立即触发场景中，0代表不抑制；在累计触发场景，0代表只告警一次。 - 300：代表满足告警触发条件后每5分钟告警一次。 - 600：代表满足告警触发条件后每10分钟告警一次。 - 900：代表满足告警触发条件后每15分钟告警一次。 - 1800：代表满足告警触发条件后每30分钟告警一次。 - 3600：代表满足告警触发条件后每60分钟告警一次。 - 10800：代表满足告警触发条件后每3小时告警一次。 - 21600：代表满足告警触发条件后每6小时告警一次。 - 43200：代表满足告警触发条件后每12小时告警一次。 - 86400：代表满足告警触发条件后每一天告警一次。
	SuppressDuration *AlarmHistoryItemV2ConditionSuppressDuration `json:"suppress_duration,omitempty"`
}

func (o AlarmHistoryItemV2Condition) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AlarmHistoryItemV2Condition struct{}"
	}

	return strings.Join([]string{"AlarmHistoryItemV2Condition", string(data)}, " ")
}

type AlarmHistoryItemV2ConditionPeriod struct {
	value int32
}

type AlarmHistoryItemV2ConditionPeriodEnum struct {
	E_0     AlarmHistoryItemV2ConditionPeriod
	E_1     AlarmHistoryItemV2ConditionPeriod
	E_300   AlarmHistoryItemV2ConditionPeriod
	E_1200  AlarmHistoryItemV2ConditionPeriod
	E_3600  AlarmHistoryItemV2ConditionPeriod
	E_14400 AlarmHistoryItemV2ConditionPeriod
	E_86400 AlarmHistoryItemV2ConditionPeriod
}

func GetAlarmHistoryItemV2ConditionPeriodEnum() AlarmHistoryItemV2ConditionPeriodEnum {
	return AlarmHistoryItemV2ConditionPeriodEnum{
		E_0: AlarmHistoryItemV2ConditionPeriod{
			value: 0,
		}, E_1: AlarmHistoryItemV2ConditionPeriod{
			value: 1,
		}, E_300: AlarmHistoryItemV2ConditionPeriod{
			value: 300,
		}, E_1200: AlarmHistoryItemV2ConditionPeriod{
			value: 1200,
		}, E_3600: AlarmHistoryItemV2ConditionPeriod{
			value: 3600,
		}, E_14400: AlarmHistoryItemV2ConditionPeriod{
			value: 14400,
		}, E_86400: AlarmHistoryItemV2ConditionPeriod{
			value: 86400,
		},
	}
}

func (c AlarmHistoryItemV2ConditionPeriod) Value() int32 {
	return c.value
}

func (c AlarmHistoryItemV2ConditionPeriod) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *AlarmHistoryItemV2ConditionPeriod) UnmarshalJSON(b []byte) error {
	myConverter := converter.StringConverterFactory("int32")
	if myConverter == nil {
		return errors.New("unsupported StringConverter type: int32")
	}

	interf, err := myConverter.CovertStringToInterface(strings.Trim(string(b[:]), "\""))
	if err != nil {
		return err
	}

	if val, ok := interf.(int32); ok {
		c.value = val
		return nil
	} else {
		return errors.New("convert enum data to int32 error")
	}
}

type AlarmHistoryItemV2ConditionSuppressDuration struct {
	value int32
}

type AlarmHistoryItemV2ConditionSuppressDurationEnum struct {
	E_0     AlarmHistoryItemV2ConditionSuppressDuration
	E_300   AlarmHistoryItemV2ConditionSuppressDuration
	E_600   AlarmHistoryItemV2ConditionSuppressDuration
	E_900   AlarmHistoryItemV2ConditionSuppressDuration
	E_1800  AlarmHistoryItemV2ConditionSuppressDuration
	E_3600  AlarmHistoryItemV2ConditionSuppressDuration
	E_10800 AlarmHistoryItemV2ConditionSuppressDuration
	E_21600 AlarmHistoryItemV2ConditionSuppressDuration
	E_43200 AlarmHistoryItemV2ConditionSuppressDuration
	E_86400 AlarmHistoryItemV2ConditionSuppressDuration
}

func GetAlarmHistoryItemV2ConditionSuppressDurationEnum() AlarmHistoryItemV2ConditionSuppressDurationEnum {
	return AlarmHistoryItemV2ConditionSuppressDurationEnum{
		E_0: AlarmHistoryItemV2ConditionSuppressDuration{
			value: 0,
		}, E_300: AlarmHistoryItemV2ConditionSuppressDuration{
			value: 300,
		}, E_600: AlarmHistoryItemV2ConditionSuppressDuration{
			value: 600,
		}, E_900: AlarmHistoryItemV2ConditionSuppressDuration{
			value: 900,
		}, E_1800: AlarmHistoryItemV2ConditionSuppressDuration{
			value: 1800,
		}, E_3600: AlarmHistoryItemV2ConditionSuppressDuration{
			value: 3600,
		}, E_10800: AlarmHistoryItemV2ConditionSuppressDuration{
			value: 10800,
		}, E_21600: AlarmHistoryItemV2ConditionSuppressDuration{
			value: 21600,
		}, E_43200: AlarmHistoryItemV2ConditionSuppressDuration{
			value: 43200,
		}, E_86400: AlarmHistoryItemV2ConditionSuppressDuration{
			value: 86400,
		},
	}
}

func (c AlarmHistoryItemV2ConditionSuppressDuration) Value() int32 {
	return c.value
}

func (c AlarmHistoryItemV2ConditionSuppressDuration) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *AlarmHistoryItemV2ConditionSuppressDuration) UnmarshalJSON(b []byte) error {
	myConverter := converter.StringConverterFactory("int32")
	if myConverter == nil {
		return errors.New("unsupported StringConverter type: int32")
	}

	interf, err := myConverter.CovertStringToInterface(strings.Trim(string(b[:]), "\""))
	if err != nil {
		return err
	}

	if val, ok := interf.(int32); ok {
		c.value = val
		return nil
	} else {
		return errors.New("convert enum data to int32 error")
	}
}
