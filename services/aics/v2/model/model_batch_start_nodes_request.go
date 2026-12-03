package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchStartNodesRequest Request Object
type BatchStartNodesRequest struct {
	Body *BatchOperateNodesRequestBody `json:"body,omitempty"`
}

func (o BatchStartNodesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchStartNodesRequest struct{}"
	}

	return strings.Join([]string{"BatchStartNodesRequest", string(data)}, " ")
}
