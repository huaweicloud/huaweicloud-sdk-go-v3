package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListSystemMetricMetaResponse Response Object
type ListSystemMetricMetaResponse struct {

	// **参数解释**： 云服务指标列表条目，包含云服务指标的详细信息。
	SystemMetrics *[]MetricItem `json:"system_metrics,omitempty"`

	// **参数解释**： 记录总数。
	Count          *int32 `json:"count,omitempty"`
	HttpStatusCode int    `json:"-"`
}

func (o ListSystemMetricMetaResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListSystemMetricMetaResponse struct{}"
	}

	return strings.Join([]string{"ListSystemMetricMetaResponse", string(data)}, " ")
}
