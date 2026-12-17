package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// PublicIpReq **参数解释：** 弹性公网IP请求，包含弹性公网IP的ID及所在区域。 **约束限制：** 不涉及。
type PublicIpReq struct {

	// **参数解释：** 弹性公网IP（EIP）所属的区域。 获取方式：通过查询区域列表接口或参见地区和终端节点获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Region *string `json:"region,omitempty"`

	// **参数解释：** 弹性公网IP（EIP）的ID。 获取方式：通过查询弹性公网IP列表接口获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Id *string `json:"id,omitempty"`
}

func (o PublicIpReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "PublicIpReq struct{}"
	}

	return strings.Join([]string{"PublicIpReq", string(data)}, " ")
}
