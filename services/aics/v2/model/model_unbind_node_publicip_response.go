package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UnbindNodePublicipResponse Response Object
type UnbindNodePublicipResponse struct {
	HttpStatusCode int `json:"-"`
}

func (o UnbindNodePublicipResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UnbindNodePublicipResponse struct{}"
	}

	return strings.Join([]string{"UnbindNodePublicipResponse", string(data)}, " ")
}
