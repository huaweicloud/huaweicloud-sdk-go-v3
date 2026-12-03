package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BindNodePublicipResponse Response Object
type BindNodePublicipResponse struct {
	Publicip       *BindNodePublicipResponseBodyPublicip `json:"publicip,omitempty"`
	HttpStatusCode int                                   `json:"-"`
}

func (o BindNodePublicipResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BindNodePublicipResponse struct{}"
	}

	return strings.Join([]string{"BindNodePublicipResponse", string(data)}, " ")
}
