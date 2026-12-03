package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListProviderTemplatesRequest Request Object
type ListProviderTemplatesRequest struct {

	// 偏移量，从0开始。
	Offset *int32 `json:"offset,omitempty"`

	// 每页数量，默认20，最大100。
	Limit *int32 `json:"limit,omitempty"`
}

func (o ListProviderTemplatesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListProviderTemplatesRequest struct{}"
	}

	return strings.Join([]string{"ListProviderTemplatesRequest", string(data)}, " ")
}
