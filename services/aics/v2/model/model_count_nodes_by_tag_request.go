package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CountNodesByTagRequest Request Object
type CountNodesByTagRequest struct {
	Body *ResourceInstanceListQueryRequestBody `json:"body,omitempty"`
}

func (o CountNodesByTagRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CountNodesByTagRequest struct{}"
	}

	return strings.Join([]string{"CountNodesByTagRequest", string(data)}, " ")
}
