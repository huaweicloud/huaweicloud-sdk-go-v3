package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListImageHypernodeTypeFamiliesRequest Request Object
type ListImageHypernodeTypeFamiliesRequest struct {

	// **参数解释**: IMS镜像ID，用于唯一标识一个IMS镜像。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。可通过查询镜像列表获取。 **默认取值**: 不涉及。
	ImageId string `json:"image_id"`

	// **参数解释**: 分页查询单页记录数量。 **约束限制**: 不涉及。 **取值范围**: 1~100。 **默认取值**: 20。
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**: 分页标记，本次请求获取该标记后的资源，base64编码。 **约束限制**: 不涉及。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	Marker *string `json:"marker,omitempty"`
}

func (o ListImageHypernodeTypeFamiliesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListImageHypernodeTypeFamiliesRequest struct{}"
	}

	return strings.Join([]string{"ListImageHypernodeTypeFamiliesRequest", string(data)}, " ")
}
