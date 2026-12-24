package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ApprovalBatchApproveResult 批量审批单条处理结果。
type ApprovalBatchApproveResult struct {

	// 审批单ID。
	Id *string `json:"id,omitempty"`

	// 处理结果。
	RetStatus *string `json:"ret_status,omitempty"`

	// 失败原因。
	ErrorMsg *string `json:"error_msg,omitempty"`
}

func (o ApprovalBatchApproveResult) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ApprovalBatchApproveResult struct{}"
	}

	return strings.Join([]string{"ApprovalBatchApproveResult", string(data)}, " ")
}
