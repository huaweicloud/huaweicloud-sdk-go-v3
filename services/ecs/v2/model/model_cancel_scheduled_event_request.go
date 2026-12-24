package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CancelScheduledEventRequest Request Object
type CancelScheduledEventRequest struct {

	// resource id
	Id string `json:"id"`
}

func (o CancelScheduledEventRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CancelScheduledEventRequest struct{}"
	}

	return strings.Join([]string{"CancelScheduledEventRequest", string(data)}, " ")
}
