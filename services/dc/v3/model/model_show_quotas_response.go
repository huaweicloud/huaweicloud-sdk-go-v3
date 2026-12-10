package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowQuotasResponse Response Object
type ShowQuotasResponse struct {

	// **参数解释：** 操作请求ID **取值范围：** 不涉及
	RequestId *string `json:"request_id,omitempty"`

	Quotas         *ShowQuotasResponseBodyQuotas `json:"quotas,omitempty"`
	HttpStatusCode int                           `json:"-"`
}

func (o ShowQuotasResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowQuotasResponse struct{}"
	}

	return strings.Join([]string{"ShowQuotasResponse", string(data)}, " ")
}
