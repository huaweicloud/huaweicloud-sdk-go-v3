package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateNodeMetadataResponse Response Object
type UpdateNodeMetadataResponse struct {
	HttpStatusCode int `json:"-"`
}

func (o UpdateNodeMetadataResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateNodeMetadataResponse struct{}"
	}

	return strings.Join([]string{"UpdateNodeMetadataResponse", string(data)}, " ")
}
