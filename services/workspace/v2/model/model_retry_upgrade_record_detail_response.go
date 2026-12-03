package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RetryUpgradeRecordDetailResponse Response Object
type RetryUpgradeRecordDetailResponse struct {

	// 任务id
	JobId          *string `json:"job_id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o RetryUpgradeRecordDetailResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RetryUpgradeRecordDetailResponse struct{}"
	}

	return strings.Join([]string{"RetryUpgradeRecordDetailResponse", string(data)}, " ")
}
