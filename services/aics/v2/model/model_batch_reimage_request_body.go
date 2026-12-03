package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchReimageRequestBody **参数解释** : 批量更换镜像请求体。 **约束限制** : hypernode_ids和node_ids互斥，只能选择其中一种模式。 **取值范围** : 不涉及。 **默认取值** : 不涉及。
type BatchReimageRequestBody struct {

	// **参数解释** : 超节点ID列表。 **约束限制** : 与node_ids互斥，最多3个超节点ID。 **取值范围** : 不涉及。 **默认取值** : 不涉及。
	HypernodeIds *[]string `json:"hypernode_ids,omitempty"`

	// **参数解释** : 节点ID列表。 **约束限制** : 单次最多128个，与hypernode_ids互斥。 **取值范围** : 不涉及。 **默认取值** : 不涉及。
	NodeIds *[]string `json:"node_ids,omitempty"`

	// **参数解释** : 镜像ID。 **约束限制** : 不涉及 **取值范围** : UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值** : 不涉及。
	ImageId string `json:"image_id"`

	// **参数解释** : 用户数据，需要对原始信息进行Base64编码。 **约束限制** : 长度1~40960。 **取值范围** : 不涉及。 **默认取值** : 不涉及。
	UserData *string `json:"user_data,omitempty"`

	// **参数解释** : 是否自动启动。 **约束限制** : 不涉及。 **取值范围** :  - true - false  **默认取值** : 不涉及。
	AutoStart *bool `json:"auto_start,omitempty"`

	// **参数解释** : 密钥对名称。 **约束限制** : 长度1~128。 **取值范围** : 不涉及。 **默认取值** : 不涉及。
	KeypairName *string `json:"keypair_name,omitempty"`
}

func (o BatchReimageRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchReimageRequestBody struct{}"
	}

	return strings.Join([]string{"BatchReimageRequestBody", string(data)}, " ")
}
