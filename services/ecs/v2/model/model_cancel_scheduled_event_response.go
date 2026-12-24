package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CancelScheduledEventResponse Response Object
type CancelScheduledEventResponse struct {
	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o CancelScheduledEventResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CancelScheduledEventResponse struct{}"
	}

	return strings.Join([]string{"CancelScheduledEventResponse", string(data)}, " ")
}
