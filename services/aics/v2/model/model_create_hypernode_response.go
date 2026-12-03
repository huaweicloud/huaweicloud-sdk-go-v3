package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateHypernodeResponse Response Object
type CreateHypernodeResponse struct {

	// **参数解释**: 订单ID。包周期（prePaid）创建时返回CBC订单号；按需（postPaid）无CBC订单号，不返回该字段。 **取值范围**: 不涉及。
	OrderId *string `json:"order_id,omitempty"`

	// **参数解释**: 创建任务的ID。该任务ID在租户完成付款之后，才能在operation接口中查询。 **取值范围**: 不涉及。
	BatchId        *string `json:"batch_id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o CreateHypernodeResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateHypernodeResponse struct{}"
	}

	return strings.Join([]string{"CreateHypernodeResponse", string(data)}, " ")
}
