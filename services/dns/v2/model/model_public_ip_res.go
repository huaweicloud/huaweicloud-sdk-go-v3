package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type PublicIpRes struct {

	// **参数解释：** 弹性公网IP（EIP）所属的区域。 **取值范围：** 不涉及。
	Region *string `json:"region,omitempty"`

	// **参数解释：** 弹性公网IP（EIP）的ID。 **取值范围：** 不涉及。
	Id *string `json:"id,omitempty"`

	// **参数解释：** 弹性公网IP（EIP）的IP地址。 **取值范围：** 不涉及。
	Address *string `json:"address,omitempty"`
}

func (o PublicIpRes) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "PublicIpRes struct{}"
	}

	return strings.Join([]string{"PublicIpRes", string(data)}, " ")
}
