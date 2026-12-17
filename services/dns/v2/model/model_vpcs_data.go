package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type VpcsData struct {

	// **参数解释：** VPC的ID。 **取值范围：** 不涉及。
	Id *string `json:"id,omitempty"`

	// **参数解释：** VPC下入站终端节点的数量。 **取值范围：** 不涉及。
	InboundEndpointCount *int32 `json:"inbound_endpoint_count,omitempty"`

	// **参数解释：** VPC下出站终端节点的数量。 **取值范围：** 不涉及。
	OutboundEndpointCount *int32 `json:"outbound_endpoint_count,omitempty"`
}

func (o VpcsData) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "VpcsData struct{}"
	}

	return strings.Join([]string{"VpcsData", string(data)}, " ")
}
