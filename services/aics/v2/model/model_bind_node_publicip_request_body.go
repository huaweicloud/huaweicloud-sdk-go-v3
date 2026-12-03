package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BindNodePublicipRequestBody **参数解释** : 绑定EIP请求体。 **约束限制** : 不涉及。 **取值范围** : 不涉及。 **默认取值** : 不涉及。
type BindNodePublicipRequestBody struct {

	// **参数解释** : 弹性公网IP ID。 **约束限制** : 不涉及。 **取值范围** : UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值** : 不涉及。
	PublicipId string `json:"publicip_id"`
}

func (o BindNodePublicipRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BindNodePublicipRequestBody struct{}"
	}

	return strings.Join([]string{"BindNodePublicipRequestBody", string(data)}, " ")
}
