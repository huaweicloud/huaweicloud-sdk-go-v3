package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type ListPtrRecordsFloatingResp struct {

	// **参数解释：** 反向解析记录的ID。 **取值范围：** 格式形如{region}:{floatingip_id}。
	Id *string `json:"id,omitempty"`

	// **参数解释：** 反向解析记录对应的域名。 **取值范围：** 不涉及。
	Ptrdname *string `json:"ptrdname,omitempty"`

	// **参数解释：** 对反向解析记录的描述。 **取值范围：** 不涉及。
	Description *string `json:"description,omitempty"`

	// **参数解释：** 反向解析记录在本地DNS服务器的缓存时间，缓存时间越长更新生效越慢，以秒为单位。 **取值范围：** 不涉及。
	Ttl *int32 `json:"ttl,omitempty"`

	// **参数解释：** 弹性公网IP的IP地址。 **取值范围：** 不涉及。
	Address *string `json:"address,omitempty"`

	// **参数解释：** 资源状态。 **取值范围：** - ACTIVE：正常 - PENDING_CREATE：创建中 - PENDING_UPDATE：更新中 - PENDING_DELETE：删除中 - PENDING_FREEZE：冻结中 - FREEZE：冻结 - ILLEGAL：违规冻结 - POLICE：公安冻结 - ERROR：失败
	Status *string `json:"status,omitempty"`

	// **参数解释：** 对该资源的当前操作。 **取值范围：** - CREATE：创建操作 - UPDATE：更新操作 - DELETE：删除操作 - NONE：无操作
	Action *string `json:"action,omitempty"`

	Links *PageLink `json:"links,omitempty"`

	// **参数解释：** 资源标签。 **取值范围：** 不涉及。
	Tags *[]Tag `json:"tags,omitempty"`

	// **参数解释：** 资源所属的企业项目ID。 **取值范围：** 长度不超过36个字符。
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`
}

func (o ListPtrRecordsFloatingResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListPtrRecordsFloatingResp struct{}"
	}

	return strings.Join([]string{"ListPtrRecordsFloatingResp", string(data)}, " ")
}
