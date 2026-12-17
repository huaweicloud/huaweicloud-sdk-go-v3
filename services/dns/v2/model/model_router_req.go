package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RouterReq **参数解释：** 关联VPC（Router）请求，包含关联VPC的ID及所在region。 **约束限制：** 不涉及。
type RouterReq struct {

	// **参数解释：** 关联VPC的ID。 获取方式：通过查询虚拟私有云VPC列表接口获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	RouterId string `json:"router_id"`

	// **参数解释：** 关联VPC所在的region。 获取方式：通过查询区域列表接口获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	RouterRegion *string `json:"router_region,omitempty"`
}

func (o RouterReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RouterReq struct{}"
	}

	return strings.Join([]string{"RouterReq", string(data)}, " ")
}
