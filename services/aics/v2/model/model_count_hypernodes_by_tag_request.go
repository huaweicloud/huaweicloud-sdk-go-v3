package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CountHypernodesByTagRequest Request Object
type CountHypernodesByTagRequest struct {
	Body *ResourceInstanceListQueryRequestBody `json:"body,omitempty"`
}

func (o CountHypernodesByTagRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CountHypernodesByTagRequest struct{}"
	}

	return strings.Join([]string{"CountHypernodesByTagRequest", string(data)}, " ")
}
