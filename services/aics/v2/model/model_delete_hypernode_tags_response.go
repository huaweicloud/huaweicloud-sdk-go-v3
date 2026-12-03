package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteHypernodeTagsResponse Response Object
type DeleteHypernodeTagsResponse struct {
	HttpStatusCode int `json:"-"`
}

func (o DeleteHypernodeTagsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteHypernodeTagsResponse struct{}"
	}

	return strings.Join([]string{"DeleteHypernodeTagsResponse", string(data)}, " ")
}
