package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RetryUpgradeRecordDetailRequestBody 根据升级记录详情重试请求
type RetryUpgradeRecordDetailRequestBody struct {

	// 操作对象ID
	ObjectId *string `json:"object_id,omitempty"`
}

func (o RetryUpgradeRecordDetailRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RetryUpgradeRecordDetailRequestBody struct{}"
	}

	return strings.Join([]string{"RetryUpgradeRecordDetailRequestBody", string(data)}, " ")
}
