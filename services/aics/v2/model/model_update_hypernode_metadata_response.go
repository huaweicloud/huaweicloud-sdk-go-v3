package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateHypernodeMetadataResponse Response Object
type UpdateHypernodeMetadataResponse struct {
	HttpStatusCode int `json:"-"`
}

func (o UpdateHypernodeMetadataResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateHypernodeMetadataResponse struct{}"
	}

	return strings.Join([]string{"UpdateHypernodeMetadataResponse", string(data)}, " ")
}
