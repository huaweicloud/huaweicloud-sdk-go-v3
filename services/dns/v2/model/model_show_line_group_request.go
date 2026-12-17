package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowLineGroupRequest Request Object
type ShowLineGroupRequest struct {

	// **参数解释：** 线路分组ID。 获取方式：通过查询线路分组列表（ListLineGroups）接口获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	LinegroupId string `json:"linegroup_id"`
}

func (o ShowLineGroupRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowLineGroupRequest struct{}"
	}

	return strings.Join([]string{"ShowLineGroupRequest", string(data)}, " ")
}
