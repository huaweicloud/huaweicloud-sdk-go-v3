package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchApproveOrdersBody 批量审批通过工单请求体。
type BatchApproveOrdersBody struct {

	// 待批量通过的审批单ID列表。
	Ids []string `json:"ids"`

	// 第三方审批理由。
	Reason *string `json:"reason,omitempty"`
}

func (o BatchApproveOrdersBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchApproveOrdersBody struct{}"
	}

	return strings.Join([]string{"BatchApproveOrdersBody", string(data)}, " ")
}
