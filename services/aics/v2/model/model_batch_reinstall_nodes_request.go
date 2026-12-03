package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchReinstallNodesRequest Request Object
type BatchReinstallNodesRequest struct {
	Body *BatchReinstallRequestBody `json:"body,omitempty"`
}

func (o BatchReinstallNodesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchReinstallNodesRequest struct{}"
	}

	return strings.Join([]string{"BatchReinstallNodesRequest", string(data)}, " ")
}
