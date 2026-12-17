package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// QuotasResp **参数解释**： 资源配额。
type QuotasResp struct {

	// **参数解释**： 资源配额列表，包含配额类型、已使用配额数、单位、配额总数、最小值和最大值等信息。
	Resources []ResourceQuotasResp `json:"resources"`
}

func (o QuotasResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "QuotasResp struct{}"
	}

	return strings.Join([]string{"QuotasResp", string(data)}, " ")
}
