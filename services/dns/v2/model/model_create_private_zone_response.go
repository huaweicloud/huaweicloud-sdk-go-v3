package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreatePrivateZoneResponse Response Object
type CreatePrivateZoneResponse struct {

	// **参数解释：** 域名的ID。 **取值范围：** 不涉及。
	Id *string `json:"id,omitempty"`

	// **参数解释：** 域名。 **取值范围：** 不涉及。
	Name *string `json:"name,omitempty"`

	// **参数解释：** 域名的描述信息，长度不超过255个字符。 **取值范围：** 不涉及。
	Description *string `json:"description,omitempty"`

	// **参数解释：** 管理该域名的管理员邮箱，用于生成该域名的SOA记录。 **取值范围：** 不涉及。
	Email *string `json:"email,omitempty"`

	// **参数解释：** 域名类型。 **取值范围：** - private：内网域名。
	ZoneType *string `json:"zone_type,omitempty"`

	// **参数解释：** 该域名下SOA记录中的有效缓存时间，以秒为单位。 **取值范围：** 1~2147483647。
	Ttl *int32 `json:"ttl,omitempty"`

	// **参数解释：** 该域名下SOA记录中用于标识域名文件变更的序列值，用于主从节点同步。 该参数暂未使用。 **取值范围：** 不涉及。
	Serial *int32 `json:"serial,omitempty"`

	// **参数解释：** 内网域名状态。 **取值范围：** - ACTIVE：正常 - PENDING_CREATE：创建中 - DISABLE：暂停
	Status *string `json:"status,omitempty"`

	// **参数解释：** 该域名下的记录集个数。 **取值范围：** 不涉及。
	RecordNum *int32 `json:"record_num,omitempty"`

	// **参数解释：** 内网域名的子域名递归解析代理模式。 **取值范围：** - AUTHORITY：当前域名未开启递归解析代理 - RECURSIVE：当前域名已开启递归解析代理
	ProxyPattern *string `json:"proxy_pattern,omitempty"`

	// **参数解释：** 托管该域名的pool，由系统分配。 **取值范围：** 不涉及。
	PoolId *string `json:"pool_id,omitempty"`

	// **参数解释：** 域名所属的项目ID。 **取值范围：** 不涉及。
	ProjectId *string `json:"project_id,omitempty"`

	// **参数解释：** 域名的创建时间。 使用UTC+0时间格式，格式为yyyy-MM-dd'T'HH:mm:ss.SSS，例如：2023-01-01T12:00:00.000。 **取值范围：** 不涉及。
	CreatedAt *string `json:"created_at,omitempty"`

	// **参数解释：** 域名的最近一次修改时间。 使用UTC+0时间格式，格式为yyyy-MM-dd'T'HH:mm:ss.SSS，例如：2023-01-01T12:00:00.000。 **取值范围：** 不涉及。
	UpdatedAt *string `json:"updated_at,omitempty"`

	Links *PageLink `json:"links,omitempty"`

	// **参数解释：** 主从模式中，从DNS服务器获取DNS信息。目前暂未使用。该字段为字符串数组，每个元素为主DNS服务器的IP地址。
	Masters *[]string `json:"masters,omitempty"`

	Router         *RouterWithStatus `json:"router,omitempty"`
	HttpStatusCode int               `json:"-"`
}

func (o CreatePrivateZoneResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreatePrivateZoneResponse struct{}"
	}

	return strings.Join([]string{"CreatePrivateZoneResponse", string(data)}, " ")
}
