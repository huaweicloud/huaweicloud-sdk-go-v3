package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListAssetsRecordsRequest Request Object
type ListAssetsRecordsRequest struct {

	// 工单完成起始时间，ISO-8601 UTC 时间（带时区），格式如 2024-12-01T16:00:00.000Z。不传时默认取当前时间往前6个月；传入时不能早于当前时间往前6个月（仅支持查询近6个月数据）
	StartCompletedTime *string `json:"start_completed_time,omitempty"`

	// 工单完成结束时间，ISO-8601 UTC 时间（带时区），格式如 2024-12-01T16:00:00.000Z
	EndCompletedTime *string `json:"end_completed_time,omitempty"`

	// 偏移量，从 0 开始
	Offset int32 `json:"offset"`

	// 每页条目数量
	Limit int32 `json:"limit"`
}

func (o ListAssetsRecordsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListAssetsRecordsRequest struct{}"
	}

	return strings.Join([]string{"ListAssetsRecordsRequest", string(data)}, " ")
}
