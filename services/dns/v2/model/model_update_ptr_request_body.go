package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdatePtrRequestBody **参数解释：** 修改反向解析记录请求，包含弹性公网IP及待修改的解析记录值等信息。 **约束限制：** 不涉及。
type UpdatePtrRequestBody struct {

	// **参数解释：** 反向解析记录对应的域名列表。 该字段为字符串数组，每个元素为一个反向解析记录的域名。 **约束限制：** 最大个数不超过10个。
	Ptrdnames []string `json:"ptrdnames"`

	// **参数解释：** 对反向解析记录的描述。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Description *string `json:"description,omitempty"`

	// **参数解释：** 反向解析记录在本地DNS服务器的缓存时间，缓存时间越长更新生效越慢，以秒为单位。 **约束限制：** 不涉及。 **取值范围：** 1~2147483647。 **默认取值：** 不涉及。
	Ttl *int32 `json:"ttl,omitempty"`
}

func (o UpdatePtrRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdatePtrRequestBody struct{}"
	}

	return strings.Join([]string{"UpdatePtrRequestBody", string(data)}, " ")
}
