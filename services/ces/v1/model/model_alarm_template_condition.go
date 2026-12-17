package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// AlarmTemplateCondition 创建自定义告警模板的告警策略。
type AlarmTemplateCondition struct {

	// **参数解释**： 阈值符号。 **约束限制**： 指标告警可以使用的阈值符号有>、>=、<、<=、=、!=、cycle_decrease、cycle_increase、cycle_wave； 事件告警可以使用的阈值符号为>、>=、<、<=、=、!=。 **取值范围**： - \\> 大于 - < 小于 - \\>= 大于等于 - <= 小于等于 - = 等于 - != 不等于 - cycle_decrease 环比下降 - cycle_increase 环比上升 - cycle_wave 环比波动 **取值范围**： 不涉及
	ComparisonOperator string `json:"comparison_operator"`

	// **参数解释**： 触发告警的连续发生次数。 **约束限制**： 不涉及 **取值范围**： 整数，取值范围1~5。 **默认取值**： 不涉及
	Count int32 `json:"count"`

	Filter *Filter `json:"filter"`

	// **参数解释**： 指标周期，单位是秒。如想了解各个云服务的指标原始周期可以参考[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。  **约束限制**： 不涉及 **取值范围**：  枚举值  - 0：代表立即触发，仅限事件场景使用。 - 1：代表指标的原始周期，比如RDS监控指标原始周期是60s，表示该RDS指标按60s周期为一个数据点参与告警计算。 - 300：代表指标按5分钟聚合周期为一个数据点参与告警计算。 - 1200：代表指标按20分钟聚合周期为一个数据点参与告警计算。 - 3600：代表指标按1小时聚合周期为一个数据点参与告警计算。 - 14400：代表指标按4小时聚合周期为一个数据点参与告警计算。 - 86400：代表指标按1天聚合周期为一个数据点参与告警计算。  **默认取值**：  不涉及
	Period AlarmTemplateConditionPeriod `json:"period"`

	// **参数解释**： 指标或事件数据的单位。 **约束限制**： 不涉及 **取值范围**： 长度为[0,32]个字符。 **默认取值**： 不涉及
	Unit *string `json:"unit,omitempty"`

	// **参数解释**： 告警阈值。具体阈值取值范围请参见附录中各服务监控指标中取值范围，您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。 **约束限制**： 单一阈值时value和alarm_level配对使用，当hierarchical_value和value同时使用时以hierarchical_value为准。 **取值范围**： 最小值为-1.7976931348623157e+108，最大值为1.7976931348623157e+108。           **默认取值**： 不涉及
	Value float64 `json:"value"`

	SuppressDuration *SuppressDuration `json:"suppress_duration,omitempty"`
}

func (o AlarmTemplateCondition) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AlarmTemplateCondition struct{}"
	}

	return strings.Join([]string{"AlarmTemplateCondition", string(data)}, " ")
}

type AlarmTemplateConditionPeriod struct {
	value int32
}

type AlarmTemplateConditionPeriodEnum struct {
	E_0     AlarmTemplateConditionPeriod
	E_1     AlarmTemplateConditionPeriod
	E_300   AlarmTemplateConditionPeriod
	E_1200  AlarmTemplateConditionPeriod
	E_3600  AlarmTemplateConditionPeriod
	E_14400 AlarmTemplateConditionPeriod
	E_86400 AlarmTemplateConditionPeriod
}

func GetAlarmTemplateConditionPeriodEnum() AlarmTemplateConditionPeriodEnum {
	return AlarmTemplateConditionPeriodEnum{
		E_0: AlarmTemplateConditionPeriod{
			value: 0,
		}, E_1: AlarmTemplateConditionPeriod{
			value: 1,
		}, E_300: AlarmTemplateConditionPeriod{
			value: 300,
		}, E_1200: AlarmTemplateConditionPeriod{
			value: 1200,
		}, E_3600: AlarmTemplateConditionPeriod{
			value: 3600,
		}, E_14400: AlarmTemplateConditionPeriod{
			value: 14400,
		}, E_86400: AlarmTemplateConditionPeriod{
			value: 86400,
		},
	}
}

func (c AlarmTemplateConditionPeriod) Value() int32 {
	return c.value
}

func (c AlarmTemplateConditionPeriod) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *AlarmTemplateConditionPeriod) UnmarshalJSON(b []byte) error {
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
