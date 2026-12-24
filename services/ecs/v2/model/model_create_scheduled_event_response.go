package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateScheduledEventResponse Response Object
type CreateScheduledEventResponse struct {
	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o CreateScheduledEventResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateScheduledEventResponse struct{}"
	}

	return strings.Join([]string{"CreateScheduledEventResponse", string(data)}, " ")
}
