package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListSystemMetricMetaRequest Request Object
type ListSystemMetricMetaRequest struct {

	// **参数解释** 语种。 **约束限制** 不涉及。 **取值范围** - zh-cn：中文简体 - en-us：英语 - pt-br：葡萄牙语 - es-us：西班牙语 **默认取值** 不涉及
	Language string `json:"language"`

	// **参数解释** 云服务命名空间。 **约束限制** 不涉及 **取值范围** 长度范围[3,32]，以字母开头，中间用\".\"分隔，分隔后每部分以字母开头，由字母、数字、下划线组成。 **默认取值** 不涉及
	Namespace *string `json:"namespace,omitempty"`

	// **参数解释** 维度名，多维度场景时维度名之间逗号分隔，例如：instance_id,node_id。 **约束限制** 不涉及 **取值范围** 多维度用\",\"分隔，只能包含0-9、a-z、A-Z、_、-、#、/、(、)，每个维度的最大长度为32。字符串总长度最小为1，最大为131。 **默认取值** 不涉及
	DimName *string `json:"dim_name,omitempty"`

	// **参数解释** 系统指标名。 **约束限制** 不涉及 **取值范围** 长度范围[1,96]，以字母开头，由字母、数字、下划线、中划线组成。 **默认取值** 不涉及
	MetricName *string `json:"metric_name,omitempty"`

	// **参数解释** 分页偏移量。 **约束限制** 不涉及 **取值范围** 最小值0，最大值999999999。 **默认取值** 0
	Offset *int32 `json:"offset,omitempty"`

	// **参数解释** 分页大小。 **约束限制** 不涉及。 **取值范围** 在[1,2000]区间内。 **默认取值** 1000
	Limit *int32 `json:"limit,omitempty"`
}

func (o ListSystemMetricMetaRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListSystemMetricMetaRequest struct{}"
	}

	return strings.Join([]string{"ListSystemMetricMetaRequest", string(data)}, " ")
}
