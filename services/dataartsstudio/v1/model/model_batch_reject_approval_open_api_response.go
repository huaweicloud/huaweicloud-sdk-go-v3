package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchRejectApprovalOpenApiResponse Response Object
type BatchRejectApprovalOpenApiResponse struct {

	// 逐单处理结果。
	Results        *[]ApprovalBatchApproveResult `json:"results,omitempty"`
	HttpStatusCode int                           `json:"-"`
}

func (o BatchRejectApprovalOpenApiResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchRejectApprovalOpenApiResponse struct{}"
	}

	return strings.Join([]string{"BatchRejectApprovalOpenApiResponse", string(data)}, " ")
}
