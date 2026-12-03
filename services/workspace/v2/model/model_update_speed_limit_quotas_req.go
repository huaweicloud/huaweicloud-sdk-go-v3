package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateSpeedLimitQuotasReq 更新限速配额请求。
type UpdateSpeedLimitQuotasReq struct {

	// 限速配额列表。
	SpeedLimitQuotas []SpeedLimitQuotaItem `json:"speed_limit_quotas"`
}

func (o UpdateSpeedLimitQuotasReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateSpeedLimitQuotasReq struct{}"
	}

	return strings.Join([]string{"UpdateSpeedLimitQuotasReq", string(data)}, " ")
}
