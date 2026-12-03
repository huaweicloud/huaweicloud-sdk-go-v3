package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListOperationsResponse Response Object
type ListOperationsResponse struct {
	Operations *[]Operation `json:"operations,omitempty"`

	PageInfo       *PageInfo `json:"page_info,omitempty"`
	HttpStatusCode int       `json:"-"`
}

func (o ListOperationsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListOperationsResponse struct{}"
	}

	return strings.Join([]string{"ListOperationsResponse", string(data)}, " ")
}
