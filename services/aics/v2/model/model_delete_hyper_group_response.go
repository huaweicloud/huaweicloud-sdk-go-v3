package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteHyperGroupResponse Response Object
type DeleteHyperGroupResponse struct {
	HttpStatusCode int `json:"-"`
}

func (o DeleteHyperGroupResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteHyperGroupResponse struct{}"
	}

	return strings.Join([]string{"DeleteHyperGroupResponse", string(data)}, " ")
}
