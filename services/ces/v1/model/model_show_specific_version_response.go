package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowSpecificVersionResponse Response Object
type ShowSpecificVersionResponse struct {
	Version        *ApiVersionResp `json:"version,omitempty"`
	HttpStatusCode int             `json:"-"`
}

func (o ShowSpecificVersionResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowSpecificVersionResponse struct{}"
	}

	return strings.Join([]string{"ShowSpecificVersionResponse", string(data)}, " ")
}
