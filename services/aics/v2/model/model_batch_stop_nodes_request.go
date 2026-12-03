package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchStopNodesRequest Request Object
type BatchStopNodesRequest struct {
	Body *BatchOperateNodesRequestBody `json:"body,omitempty"`
}

func (o BatchStopNodesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchStopNodesRequest struct{}"
	}

	return strings.Join([]string{"BatchStopNodesRequest", string(data)}, " ")
}
