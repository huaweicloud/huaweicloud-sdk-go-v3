package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// PatchPluginResponse Response Object
type PatchPluginResponse struct {
	Spec           *PluginSpec `json:"spec,omitempty"`
	HttpStatusCode int         `json:"-"`
}

func (o PatchPluginResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "PatchPluginResponse struct{}"
	}

	return strings.Join([]string{"PatchPluginResponse", string(data)}, " ")
}
