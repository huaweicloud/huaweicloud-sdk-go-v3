package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchUpdateSidRequest Request Object
type BatchUpdateSidRequest struct {
	Body *BatchUpdateSidReq `json:"body,omitempty"`
}

func (o BatchUpdateSidRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchUpdateSidRequest struct{}"
	}

	return strings.Join([]string{"BatchUpdateSidRequest", string(data)}, " ")
}
