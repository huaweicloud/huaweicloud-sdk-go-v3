package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// AssociateRouterRequestBody **参数解释：** 关联Router请求，包含待关联的VPC（Router）信息。 **约束限制：** 不涉及。
type AssociateRouterRequestBody struct {
	Router *RouterReq `json:"router"`
}

func (o AssociateRouterRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AssociateRouterRequestBody struct{}"
	}

	return strings.Join([]string{"AssociateRouterRequestBody", string(data)}, " ")
}
