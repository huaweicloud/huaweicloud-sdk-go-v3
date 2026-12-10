package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowQuotasRequest Request Object
type ShowQuotasRequest struct {

	// 支持过滤的配额类型。取值范围： - physicalConnect：物理连接direct_connect实例的配额和使用量 - virtualInterface：虚拟接口virtual-interface的配额和使用量 - [connectGateway：互联网关（用于关联GEIP）的配额和使用量](tag:hws) - [geip：每个租户可以关联GEIP的配额和使用量](tag:hws) - [globalDcGateway：全域接入网关的配额和使用量](tag:hws,hws_hk) - [peerLinkPerGdgw：全域接入网关的关联连接的配额和使用量](tag:hws,hws_hk)
	Type *[]string `json:"type,omitempty"`
}

func (o ShowQuotasRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowQuotasRequest struct{}"
	}

	return strings.Join([]string{"ShowQuotasRequest", string(data)}, " ")
}
