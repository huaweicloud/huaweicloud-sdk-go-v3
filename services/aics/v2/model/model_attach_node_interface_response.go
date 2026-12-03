package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// AttachNodeInterfaceResponse Response Object
type AttachNodeInterfaceResponse struct {
	Port           *InterfaceAttachResponseBodyPort `json:"port,omitempty"`
	HttpStatusCode int                              `json:"-"`
}

func (o AttachNodeInterfaceResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AttachNodeInterfaceResponse struct{}"
	}

	return strings.Join([]string{"AttachNodeInterfaceResponse", string(data)}, " ")
}
