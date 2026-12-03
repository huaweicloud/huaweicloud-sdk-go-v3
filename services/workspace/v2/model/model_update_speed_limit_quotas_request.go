package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateSpeedLimitQuotasRequest Request Object
type UpdateSpeedLimitQuotasRequest struct {
	Body *UpdateSpeedLimitQuotasReq `json:"body,omitempty"`
}

func (o UpdateSpeedLimitQuotasRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateSpeedLimitQuotasRequest struct{}"
	}

	return strings.Join([]string{"UpdateSpeedLimitQuotasRequest", string(data)}, " ")
}
