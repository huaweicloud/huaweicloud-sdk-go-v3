package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreatePtrReq **参数解释：** 创建反向解析记录请求，包含反向解析的域名、描述、TTL及解析记录值等信息。 **约束限制：** 不涉及。
type CreatePtrReq struct {

	// **参数解释：** 反向解析记录对应的域名。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Ptrdname string `json:"ptrdname"`

	// **参数解释：** 对反向解析记录的描述。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Description *string `json:"description,omitempty"`

	// **参数解释：** 反向解析记录在本地DNS服务器的缓存时间，缓存时间越长更新生效越慢，以秒为单位。 **约束限制：** 不涉及。 **取值范围：** 1~2147483647。 **默认取值：** 不涉及。
	Ttl *int32 `json:"ttl,omitempty"`

	// **参数解释：** 反向解析关联的企业项目ID。 获取方式：通过查询企业项目列表接口获取。 **约束限制：** 不涉及。 **取值范围：** 最大长度36字节，带\"-\"连字符的UUID格式，或者是字符串\"0\"。\"0\"表示默认企业项目。 **默认取值：** 0
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`

	// **参数解释：** 资源标签。 该字段为数组，每个元素包含标签键和标签值，用于资源标签的分类管理与筛选。 **约束限制：** 不涉及。
	Tags *[]TagReq `json:"tags,omitempty"`
}

func (o CreatePtrReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreatePtrReq struct{}"
	}

	return strings.Join([]string{"CreatePtrReq", string(data)}, " ")
}
