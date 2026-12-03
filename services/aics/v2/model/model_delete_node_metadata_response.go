package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteNodeMetadataResponse Response Object
type DeleteNodeMetadataResponse struct {
	HttpStatusCode int `json:"-"`
}

func (o DeleteNodeMetadataResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteNodeMetadataResponse struct{}"
	}

	return strings.Join([]string{"DeleteNodeMetadataResponse", string(data)}, " ")
}
