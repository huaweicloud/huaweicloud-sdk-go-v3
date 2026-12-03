package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowNodeHealthSummaryResponse Response Object
type ShowNodeHealthSummaryResponse struct {
	HealthSummary  *ShowNodeHealthSummaryResponseBodyHealthSummary `json:"health_summary,omitempty"`
	HttpStatusCode int                                             `json:"-"`
}

func (o ShowNodeHealthSummaryResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowNodeHealthSummaryResponse struct{}"
	}

	return strings.Join([]string{"ShowNodeHealthSummaryResponse", string(data)}, " ")
}
