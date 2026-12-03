package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteHypernodeResponse Response Object
type DeleteHypernodeResponse struct {
	Operation      *Operation `json:"operation,omitempty"`
	HttpStatusCode int        `json:"-"`
}

func (o DeleteHypernodeResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteHypernodeResponse struct{}"
	}

	return strings.Join([]string{"DeleteHypernodeResponse", string(data)}, " ")
}
