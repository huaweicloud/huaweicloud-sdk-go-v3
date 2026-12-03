package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchReimageNodesRequest Request Object
type BatchReimageNodesRequest struct {
	Body *BatchReimageRequestBody `json:"body,omitempty"`
}

func (o BatchReimageNodesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchReimageNodesRequest struct{}"
	}

	return strings.Join([]string{"BatchReimageNodesRequest", string(data)}, " ")
}
