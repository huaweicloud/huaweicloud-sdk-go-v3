package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateScheduledEventRequest Request Object
type CreateScheduledEventRequest struct {

	// 实例ID
	InstanceId string `json:"instance_id"`

	Body *Event `json:"body,omitempty"`
}

func (o CreateScheduledEventRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateScheduledEventRequest struct{}"
	}

	return strings.Join([]string{"CreateScheduledEventRequest", string(data)}, " ")
}
