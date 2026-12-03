package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchRebootNodesRequest Request Object
type BatchRebootNodesRequest struct {
	Body *BatchOperateNodesRequestBody `json:"body,omitempty"`
}

func (o BatchRebootNodesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchRebootNodesRequest struct{}"
	}

	return strings.Join([]string{"BatchRebootNodesRequest", string(data)}, " ")
}
