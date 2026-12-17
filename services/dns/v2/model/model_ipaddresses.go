package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// Ipaddresses **参数解释：** 终端节点IP地址请求，包含待绑定或解绑的IP地址列表。 **约束限制：** 不涉及。
type Ipaddresses struct {
	Ipaddress *IpaddressInfo `json:"ipaddress"`
}

func (o Ipaddresses) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Ipaddresses struct{}"
	}

	return strings.Join([]string{"Ipaddresses", string(data)}, " ")
}
