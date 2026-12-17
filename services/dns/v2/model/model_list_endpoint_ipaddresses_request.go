package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListEndpointIpaddressesRequest Request Object
type ListEndpointIpaddressesRequest struct {

	// **参数解释：** 终端节点ID。 获取方式：通过查询终端节点列表（ListEndpoints）接口获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	EndpointId string `json:"endpoint_id"`
}

func (o ListEndpointIpaddressesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListEndpointIpaddressesRequest struct{}"
	}

	return strings.Join([]string{"ListEndpointIpaddressesRequest", string(data)}, " ")
}
