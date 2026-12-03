package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteNodeTagsResponse Response Object
type DeleteNodeTagsResponse struct {
	HttpStatusCode int `json:"-"`
}

func (o DeleteNodeTagsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteNodeTagsResponse struct{}"
	}

	return strings.Join([]string{"DeleteNodeTagsResponse", string(data)}, " ")
}
