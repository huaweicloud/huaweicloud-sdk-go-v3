package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// AttachNodeVolumeResponse Response Object
type AttachNodeVolumeResponse struct {
	Operation      *Operation `json:"operation,omitempty"`
	HttpStatusCode int        `json:"-"`
}

func (o AttachNodeVolumeResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AttachNodeVolumeResponse struct{}"
	}

	return strings.Join([]string{"AttachNodeVolumeResponse", string(data)}, " ")
}
