package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateSpeedLimitQuotasResponse Response Object
type UpdateSpeedLimitQuotasResponse struct {

	// 限速配额列表。
	SpeedLimitQuotas *[]SpeedLimitQuotaItem `json:"speed_limit_quotas,omitempty"`
	HttpStatusCode   int                    `json:"-"`
}

func (o UpdateSpeedLimitQuotasResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateSpeedLimitQuotasResponse struct{}"
	}

	return strings.Join([]string{"UpdateSpeedLimitQuotasResponse", string(data)}, " ")
}
