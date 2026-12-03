package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowNodeHealthSummaryResponseBodyHealthSummary 节点健康状态统计
type ShowNodeHealthSummaryResponseBodyHealthSummary struct {

	// 健康节点数量
	Healthy int32 `json:"healthy"`

	// 亚健康节点数量
	SubHealthy int32 `json:"sub_healthy"`

	// 故障节点数量
	Faulty int32 `json:"faulty"`

	// 运维中节点数量
	Maintaining int32 `json:"maintaining"`

	// 节点总数
	Total int32 `json:"total"`
}

func (o ShowNodeHealthSummaryResponseBodyHealthSummary) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowNodeHealthSummaryResponseBodyHealthSummary struct{}"
	}

	return strings.Join([]string{"ShowNodeHealthSummaryResponseBodyHealthSummary", string(data)}, " ")
}
