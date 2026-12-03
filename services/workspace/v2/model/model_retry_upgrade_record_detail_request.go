package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RetryUpgradeRecordDetailRequest Request Object
type RetryUpgradeRecordDetailRequest struct {

	// 记录ID
	RecordId int64 `json:"record_id"`

	Body *RetryUpgradeRecordDetailRequestBody `json:"body,omitempty"`
}

func (o RetryUpgradeRecordDetailRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RetryUpgradeRecordDetailRequest struct{}"
	}

	return strings.Join([]string{"RetryUpgradeRecordDetailRequest", string(data)}, " ")
}
