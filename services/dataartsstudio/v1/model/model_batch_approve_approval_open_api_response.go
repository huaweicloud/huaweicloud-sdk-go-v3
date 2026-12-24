package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchApproveApprovalOpenApiResponse Response Object
type BatchApproveApprovalOpenApiResponse struct {

	// 逐单处理结果。
	Results        *[]ApprovalBatchApproveResult `json:"results,omitempty"`
	HttpStatusCode int                           `json:"-"`
}

func (o BatchApproveApprovalOpenApiResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchApproveApprovalOpenApiResponse struct{}"
	}

	return strings.Join([]string{"BatchApproveApprovalOpenApiResponse", string(data)}, " ")
}
