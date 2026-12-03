package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DetachNodeVolumeResponse Response Object
type DetachNodeVolumeResponse struct {
	Operation      *Operation `json:"operation,omitempty"`
	HttpStatusCode int        `json:"-"`
}

func (o DetachNodeVolumeResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DetachNodeVolumeResponse struct{}"
	}

	return strings.Join([]string{"DetachNodeVolumeResponse", string(data)}, " ")
}
