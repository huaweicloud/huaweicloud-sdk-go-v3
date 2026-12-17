package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateLineGroupsResponse Response Object
type UpdateLineGroupsResponse struct {

	// **参数解释：** 线路分组名称。 **取值范围：** 不涉及。
	Name *string `json:"name,omitempty"`

	// **参数解释：** 线路分组包含的解析线路ID列表。该字段为字符串数组，每个元素为一个解析线路ID。
	Lines *[]string `json:"lines,omitempty"`

	// **参数解释：** 资源状态。 **取值范围：** - ACTIVE：正常 - PENDING_CREATE：创建中 - PENDING_UPDATE：更新中 - PENDING_DELETE：删除中 - PENDING_FREEZE：冻结中 - FREEZE：冻结 - ERROR：失败
	Status *string `json:"status,omitempty"`

	// **参数解释：** 线路分组的描述信息。 **取值范围：** 不涉及。
	Description *string `json:"description,omitempty"`

	// **参数解释：** 线路分组的ID。 **取值范围：** 不涉及。
	LineId *string `json:"line_id,omitempty"`

	// **参数解释：** 创建时间。 使用UTC+0时间格式，格式为yyyy-MM-dd'T'HH:mm:ss.SSS，例如：2023-01-01T12:00:00.000。 **取值范围：** 不涉及。
	CreatedAt *string `json:"created_at,omitempty"`

	// **参数解释：** 更新时间。 使用UTC+0时间格式，格式为yyyy-MM-dd'T'HH:mm:ss.SSS，例如：2023-01-01T12:00:00.000。 **取值范围：** 不涉及。
	UpdatedAt      *string `json:"updated_at,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o UpdateLineGroupsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateLineGroupsResponse struct{}"
	}

	return strings.Join([]string{"UpdateLineGroupsResponse", string(data)}, " ")
}
