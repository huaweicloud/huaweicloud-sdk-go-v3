package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchRejectOrdersBody 批量审批拒绝工单请求体。
type BatchRejectOrdersBody struct {

	// 待批量驳回的审批单ID列表。
	Ids []string `json:"ids"`

	// 第三方审批理由。
	Reason *string `json:"reason,omitempty"`
}

func (o BatchRejectOrdersBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchRejectOrdersBody struct{}"
	}

	return strings.Join([]string{"BatchRejectOrdersBody", string(data)}, " ")
}
