package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowSpeedLimitQuotasResponse Response Object
type ShowSpeedLimitQuotasResponse struct {

	// 限速配额列表。
	SpeedLimitQuotas *[]SpeedLimitQuotaItem `json:"speed_limit_quotas,omitempty"`

	// 总数
	Count          *int32 `json:"count,omitempty"`
	HttpStatusCode int    `json:"-"`
}

func (o ShowSpeedLimitQuotasResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowSpeedLimitQuotasResponse struct{}"
	}

	return strings.Join([]string{"ShowSpeedLimitQuotasResponse", string(data)}, " ")
}
