package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateHypernodeTagsResponse Response Object
type CreateHypernodeTagsResponse struct {
	HttpStatusCode int `json:"-"`
}

func (o CreateHypernodeTagsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateHypernodeTagsResponse struct{}"
	}

	return strings.Join([]string{"CreateHypernodeTagsResponse", string(data)}, " ")
}
