package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type IpaddressInfo struct {

	// **参数解释：** 子网的ID。 获取方式：通过查询虚拟私有云VPC子网列表接口获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	SubnetId string `json:"subnet_id"`

	// **参数解释：** 自定义IP地址，需在子网的网段内部。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Ip *string `json:"ip,omitempty"`
}

func (o IpaddressInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "IpaddressInfo struct{}"
	}

	return strings.Join([]string{"IpaddressInfo", string(data)}, " ")
}
