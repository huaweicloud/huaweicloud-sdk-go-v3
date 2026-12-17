package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdatePtrReq **参数解释：** 修改反向解析记录请求，包含待修改的域名、描述、TTL及解析记录值等信息。 **约束限制：** 不涉及。
type UpdatePtrReq struct {

	// **参数解释：** 反向解析记录对应的域名。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Ptrdname string `json:"ptrdname"`

	// **参数解释：** 对反向解析记录的描述。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Description *string `json:"description,omitempty"`

	// **参数解释：** 反向解析记录在本地DNS服务器的缓存时间，缓存时间越长更新生效越慢，以秒为单位。 **约束限制：** 不涉及。 **取值范围：** 1~2147483647。 **默认取值：** 不涉及。
	Ttl *int32 `json:"ttl,omitempty"`

	// **参数解释：** 资源标签。 该字段为数组，每个元素包含标签键和标签值，用于资源标签的分类管理与筛选。 **约束限制：** 不涉及。
	Tags *[]TagReq `json:"tags,omitempty"`
}

func (o UpdatePtrReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdatePtrReq struct{}"
	}

	return strings.Join([]string{"UpdatePtrReq", string(data)}, " ")
}
