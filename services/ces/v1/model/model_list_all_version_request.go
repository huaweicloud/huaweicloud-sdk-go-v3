package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListAllVersionRequest Request Object
type ListAllVersionRequest struct {
}

func (o ListAllVersionRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListAllVersionRequest struct{}"
	}

	return strings.Join([]string{"ListAllVersionRequest", string(data)}, " ")
}
