package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateNodeTagsResponse Response Object
type CreateNodeTagsResponse struct {
	HttpStatusCode int `json:"-"`
}

func (o CreateNodeTagsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateNodeTagsResponse struct{}"
	}

	return strings.Join([]string{"CreateNodeTagsResponse", string(data)}, " ")
}
