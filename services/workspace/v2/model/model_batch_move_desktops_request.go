package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchMoveDesktopsRequest Request Object
type BatchMoveDesktopsRequest struct {
	Body *BatchMoveDesktopsReq `json:"body,omitempty"`
}

func (o BatchMoveDesktopsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchMoveDesktopsRequest struct{}"
	}

	return strings.Join([]string{"BatchMoveDesktopsRequest", string(data)}, " ")
}
