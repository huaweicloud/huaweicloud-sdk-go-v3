package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// MetricItem **参数解释**： 云服务指标列表条目，包含云服务指标的详细信息。
type MetricItem struct {

	// **参数解释**： 云服务命名空间。 **取值范围**： 字符串类型，长度为3-32个字符。
	Namespace *string `json:"namespace,omitempty"`

	// **参数解释**： 云服务命名空间国际化词条。 **取值范围**： 字符串类型，长度为1-128个字符。
	NamespaceLabel *string `json:"namespace_label,omitempty"`

	// **参数解释**： 维度名：多维度场景时,维度名之间逗号分隔，例如：\"instance_id,node_id\"。 **取值范围**： 字符串类型，长度为1-131个字符。
	DimName *string `json:"dim_name,omitempty"`

	// **参数解释**： 维度名国际化词条。 **取值范围**： 字符串类型，长度为1-515个字符。
	DimNameLabel *string `json:"dim_name_label,omitempty"`

	// **参数解释**： 系统指标名。 **取值范围**： 字符串类型，长度为1-96个字符。
	MetricName *string `json:"metric_name,omitempty"`

	// **参数解释**： 系统指标名国际化词条。 **取值范围**： 字符串类型，长度为1-128个字符。
	MetricNameLabel *string `json:"metric_name_label,omitempty"`

	// **参数解释**： 系统指标名国际化描述词条。 **取值范围**： 字符串类型，长度为1-512个字符。
	Description *string `json:"description,omitempty"`

	// **参数解释**： 指标上周周期，单位：秒。 **取值范围**： - 5: 5秒 - 10: 10秒 - 30: 30秒 - 60: 60秒 - 240: 240秒 - 300: 300秒 - 600: 600秒 - 900: 900秒 - 1800: 1800秒
	Period *int32 `json:"period,omitempty"`

	// **参数解释**： 指标单位。 **取值范围**： 字符串类型，长度为0-64个字符。
	Unit *string `json:"unit,omitempty"`

	// **参数解释**  控制指标是否连续上报。true 表示云服务按照配置的周期连续上报监控指标；false 表示云服务非连续周期上报指标。影响监控图表连续性与告警的实时性。  **取值范围**  - true：按上报周期持续上报指标  - false：非周期上报指标
	IsReportContinuously *bool `json:"is_report_continuously,omitempty"`
}

func (o MetricItem) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "MetricItem struct{}"
	}

	return strings.Join([]string{"MetricItem", string(data)}, " ")
}
