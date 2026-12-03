package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteHypernodeMetadataResponse Response Object
type DeleteHypernodeMetadataResponse struct {
	HttpStatusCode int `json:"-"`
}

func (o DeleteHypernodeMetadataResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteHypernodeMetadataResponse struct{}"
	}

	return strings.Join([]string{"DeleteHypernodeMetadataResponse", string(data)}, " ")
}
