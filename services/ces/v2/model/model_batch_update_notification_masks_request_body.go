package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// BatchUpdateNotificationMasksRequestBody **参数解释**： 通知屏蔽信请求体。 **约束限制**： 不涉及。
type BatchUpdateNotificationMasksRequestBody struct {

	// **参数解释**： 屏蔽规则名称。    **约束限制**： 不涉及。 **取值范围**： 只能为字母、数字、汉字、-、_，长度为1到64个字符；relation_type为ALARM_RULE且mask_name未设置参数值时，会将其默认为ces-alarm-auto-mask-{relation_id}，如：ces-alarm-auto-mask-al260110T163723S8DUtBVrM    **默认取值**： 不涉及。
	MaskName *string `json:"mask_name,omitempty"`

	RelationType *RelationType `json:"relation_type"`

	// **参数解释**： 关联ID列表。        **约束限制**： relation_type为ALARM_RULE时填屏蔽的告警规则ID，可通过GET /v2/{project_id}/alarms接口获取告警规则ID信息（响应体中的alarm_id字段）；relation_type为RESOURCE_POLICY_NOTIFICATION时填屏蔽的告警策略ID。包含的关联ID数量为1到100。
	RelationIds []string `json:"relation_ids"`

	// **参数解释**： 关联的资源列表   **约束限制**： 当relation_type为RESOURCE、RESOURCE_POLICY_NOTIFICATION 时必填。包含的资源数量为[1,500]
	Resources *[]Resource `json:"resources,omitempty"`

	// **参数解释**： 关联的指标名称。 **约束限制**： relation_type为RESOURCE可选填，不填视为对资源所有指标进行告警屏蔽。包含的指标数量为0到50。
	MetricNames *[]string `json:"metric_names,omitempty"`

	// **参数解释**： [天翼云、移动云不支持该字段。](tag:ctc,cmcc)按云产品维度屏蔽时的指标信息。 **约束限制**： 包含的指标数量为0到50。
	ProductMetrics *[]ProductMetric `json:"product_metrics,omitempty"`

	// **参数解释**： [天翼云、移动云不支持该字段。](tag:ctc,cmcc)资源层级。 **约束限制**： 不涉及。 **取值范围**： - product：资源层级为云产品 - dimension：资源层级为子维度 **默认取值**： 不涉及。
	ResourceLevel *BatchUpdateNotificationMasksRequestBodyResourceLevel `json:"resource_level,omitempty"`

	// **参数解释**： [天翼云、移动云不支持该字段。](tag:ctc,cmcc)资源层级为云产品时的云产品名称。 **约束限制**： 不涉及。 **取值范围**： 长度为0到128个字符。 **默认取值**： 不涉及。
	ProductName *string `json:"product_name,omitempty"`

	MaskType *MaskType `json:"mask_type"`

	// **参数解释**： 屏蔽起始日期。 **约束限制**： 不涉及。 **取值范围**： 字符长度为10，格式为：yyyy-MM-dd。 **默认取值**： 不涉及。
	StartDate *string `json:"start_date,omitempty"`

	// **参数解释**： 屏蔽起始时间。 **约束限制**： 不涉及。 **取值范围**： 字符长度为8，格式为：HH:mm:ss。 **默认取值**： 不涉及。
	StartTime *string `json:"start_time,omitempty"`

	// **参数解释**： 屏蔽截止日期。 **约束限制**： 不涉及。 **取值范围**： 字符长度为10，格式为：yyyy-MM-dd。 **默认取值**： 不涉及。
	EndDate *string `json:"end_date,omitempty"`

	// **参数解释**： 屏蔽截止时间。          **约束限制**： 不涉及。 **取值范围**： 字符长度为8，格式为：HH:mm:ss。 **默认取值**： 不涉及。
	EndTime *string `json:"end_time,omitempty"`

	// **参数解释**： 时区，形如：\"GMT-08:00\"、\"GMT+08:00\"、\"GMT+0:00\"。    **约束限制**： 不涉及。 **取值范围**： 长度为1到16个字符。           **默认取值**： 不涉及。
	EffectiveTimezone *string `json:"effective_timezone,omitempty"`
}

func (o BatchUpdateNotificationMasksRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchUpdateNotificationMasksRequestBody struct{}"
	}

	return strings.Join([]string{"BatchUpdateNotificationMasksRequestBody", string(data)}, " ")
}

type BatchUpdateNotificationMasksRequestBodyResourceLevel struct {
	value string
}

type BatchUpdateNotificationMasksRequestBodyResourceLevelEnum struct {
	DIMENSION BatchUpdateNotificationMasksRequestBodyResourceLevel
	PRODUCT   BatchUpdateNotificationMasksRequestBodyResourceLevel
}

func GetBatchUpdateNotificationMasksRequestBodyResourceLevelEnum() BatchUpdateNotificationMasksRequestBodyResourceLevelEnum {
	return BatchUpdateNotificationMasksRequestBodyResourceLevelEnum{
		DIMENSION: BatchUpdateNotificationMasksRequestBodyResourceLevel{
			value: "dimension",
		},
		PRODUCT: BatchUpdateNotificationMasksRequestBodyResourceLevel{
			value: "product",
		},
	}
}

func (c BatchUpdateNotificationMasksRequestBodyResourceLevel) Value() string {
	return c.value
}

func (c BatchUpdateNotificationMasksRequestBodyResourceLevel) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *BatchUpdateNotificationMasksRequestBodyResourceLevel) UnmarshalJSON(b []byte) error {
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
