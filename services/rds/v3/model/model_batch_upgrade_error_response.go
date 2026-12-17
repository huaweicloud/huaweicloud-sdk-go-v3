package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchUpgradeErrorResponse 批量升级实例小版本下发失败的实例信息。
type BatchUpgradeErrorResponse struct {

	// 实例ID。
	InstanceId *string `json:"instance_id,omitempty"`

	// 下发失败原因。
	FailureReason *string `json:"failure_reason,omitempty"`
}

func (o BatchUpgradeErrorResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchUpgradeErrorResponse struct{}"
	}

	return strings.Join([]string{"BatchUpgradeErrorResponse", string(data)}, " ")
}
