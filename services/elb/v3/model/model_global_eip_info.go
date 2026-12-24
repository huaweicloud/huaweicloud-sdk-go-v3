package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type GlobalEipInfo struct {

	// **参数解释**： 全域弹性公网IP（GEIP）的ID。  **取值范围**： 不涉及
	GlobalEipId *string `json:"global_eip_id,omitempty"`

	// **参数解释**： 全域弹性公网IP（GEIP）的IP地址。  **取值范围**： 不涉及
	GlobalEipAddress *string `json:"global_eip_address,omitempty"`

	// **参数解释**： IP版本号。  **取值范围**： - 4：表示IPv4地址 - 6：表示IPv6地址  [不支持IPv6，请勿设置为6。](tag:dt)
	IpVersion *int32 `json:"ip_version,omitempty"`
}

func (o GlobalEipInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "GlobalEipInfo struct{}"
	}

	return strings.Join([]string{"GlobalEipInfo", string(data)}, " ")
}
