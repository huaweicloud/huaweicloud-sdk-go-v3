package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BindNodePublicipResponseBodyPublicip **参数解释** : 弹性公网IP信息。 **取值范围** : 不涉及。
type BindNodePublicipResponseBodyPublicip struct {

	// **参数解释** : 弹性公网IP ID。 **取值范围** : 不涉及。
	Id *string `json:"id,omitempty"`

	// **参数解释** : 弹性公网IP地址。 **取值范围** : 不涉及。
	PublicIpAddress *string `json:"public_ip_address,omitempty"`
}

func (o BindNodePublicipResponseBodyPublicip) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BindNodePublicipResponseBodyPublicip struct{}"
	}

	return strings.Join([]string{"BindNodePublicipResponseBodyPublicip", string(data)}, " ")
}
