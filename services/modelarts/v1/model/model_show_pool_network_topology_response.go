package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowPoolNetworkTopologyResponse Response Object
type ShowPoolNetworkTopologyResponse struct {
	Body           *[]NetworkTopologyNode `json:"body,omitempty"`
	HttpStatusCode int                    `json:"-"`
}

func (o ShowPoolNetworkTopologyResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowPoolNetworkTopologyResponse struct{}"
	}

	return strings.Join([]string{"ShowPoolNetworkTopologyResponse", string(data)}, " ")
}
