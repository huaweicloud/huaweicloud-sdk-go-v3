package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DetachNodeInterfaceResponse Response Object
type DetachNodeInterfaceResponse struct {
	HttpStatusCode int `json:"-"`
}

func (o DetachNodeInterfaceResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DetachNodeInterfaceResponse struct{}"
	}

	return strings.Join([]string{"DetachNodeInterfaceResponse", string(data)}, " ")
}
