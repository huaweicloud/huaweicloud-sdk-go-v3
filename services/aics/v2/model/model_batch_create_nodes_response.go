package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchCreateNodesResponse Response Object
type BatchCreateNodesResponse struct {

	// **参数解释**: 订单ID。包周期（prePaid）创建时返回CBC订单号；按需（postPaid）无CBC订单号，不返回该字段。 **取值范围**: 不涉及。
	OrderId *string `json:"order_id,omitempty"`

	// **参数解释**: 批次ID。 **取值范围**: UUID格式。
	BatchId        *string `json:"batch_id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o BatchCreateNodesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchCreateNodesResponse struct{}"
	}

	return strings.Join([]string{"BatchCreateNodesResponse", string(data)}, " ")
}
