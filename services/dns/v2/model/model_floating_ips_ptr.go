package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type FloatingIpsPtr struct {

	// **参数解释：** 反向解析记录对应的域名列表，最大个数不超过10个。 该字段为字符串数组，每个元素为一个反向解析记录的域名。
	Ptrdnames *[]string `json:"ptrdnames,omitempty"`

	// **参数解释：** 反向解析记录的ID。 **取值范围：** 不涉及。
	Id *string `json:"id,omitempty"`

	Publicip *PublicIpRes `json:"publicip,omitempty"`

	// **参数解释：** 对反向解析记录的描述。 **取值范围：** 不涉及。
	Description *string `json:"description,omitempty"`

	// **参数解释：** 反向解析记录在本地DNS服务器的缓存时间，缓存时间越长更新生效越慢，以秒为单位。 **取值范围：** 1~2147483647。
	Ttl *int32 `json:"ttl,omitempty"`

	// **参数解释：** 资源状态。 **取值范围：** - ACTIVE：正常 - PENDING_CREATE：创建中 - PENDING_UPDATE：更新中 - PENDING_DELETE：删除中 - PENDING_FREEZE：冻结中 - FREEZE：冻结 - ILLEGAL：违规冻结 - POLICE：公安冻结 - ERROR：失败
	Status *string `json:"status,omitempty"`

	Links *PageLink `json:"links,omitempty"`

	// **参数解释：** 反向解析关联的企业项目ID。 **取值范围：** 最大长度36字节，带\"-\"连字符的UUID格式，或者是字符串\"0\"。\"0\"表示默认企业项目。
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`

	// **参数解释：** 资源标签。 该字段为数组，每个元素包含标签键和标签值，用于资源标签的分类管理与筛选。
	Tags *[]Tag `json:"tags,omitempty"`
}

func (o FloatingIpsPtr) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "FloatingIpsPtr struct{}"
	}

	return strings.Join([]string{"FloatingIpsPtr", string(data)}, " ")
}
