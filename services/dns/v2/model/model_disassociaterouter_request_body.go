package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DisassociaterouterRequestBody **参数解释：** 解关联Router请求，包含待解关联的VPC（Router）信息。 **约束限制：** 不涉及。
type DisassociaterouterRequestBody struct {
	Router *RouterReq `json:"router"`
}

func (o DisassociaterouterRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DisassociaterouterRequestBody struct{}"
	}

	return strings.Join([]string{"DisassociaterouterRequestBody", string(data)}, " ")
}
