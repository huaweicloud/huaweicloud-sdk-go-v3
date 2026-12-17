package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListCloudConnectionCapabilitiesResponse Response Object
type ListCloudConnectionCapabilitiesResponse struct {

	// 请求ID。
	RequestId string `json:"request_id"`

	PageInfo *PageInfo `json:"page_info,omitempty"`

	// 租户能力列表。
	Capabilities   []CloudConnectionCapabilityInfo `json:"capabilities"`
	HttpStatusCode int                             `json:"-"`
}

func (o ListCloudConnectionCapabilitiesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListCloudConnectionCapabilitiesResponse struct{}"
	}

	return strings.Join([]string{"ListCloudConnectionCapabilitiesResponse", string(data)}, " ")
}
