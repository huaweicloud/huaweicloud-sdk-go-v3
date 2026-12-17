package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListSourceIpRequest Request Object
type ListSourceIpRequest struct {

	// 防护区域，0-大陆，1-海外
	OverseasType *int32 `json:"overseas_type,omitempty"`
}

func (o ListSourceIpRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListSourceIpRequest struct{}"
	}

	return strings.Join([]string{"ListSourceIpRequest", string(data)}, " ")
}
