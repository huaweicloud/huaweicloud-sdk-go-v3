package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type RouterForRule struct {

	// **参数解释：** Router(VPC)所属VPC的ID。 获取方式：通过查询虚拟私有云VPC列表接口获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	RouterId string `json:"router_id"`
}

func (o RouterForRule) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RouterForRule struct{}"
	}

	return strings.Join([]string{"RouterForRule", string(data)}, " ")
}
