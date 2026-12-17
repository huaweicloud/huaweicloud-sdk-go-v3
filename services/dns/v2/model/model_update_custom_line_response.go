package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateCustomLineResponse Response Object
type UpdateCustomLineResponse struct {

	// **参数解释：** 解析线路ID。 **取值范围：** 不涉及。
	LineId *string `json:"line_id,omitempty"`

	// **参数解释：** 解析线路名称。 **取值范围：** 不涉及。
	Name *string `json:"name,omitempty"`

	// **参数解释：** IP地址段。 该字段为字符串数组，每个元素为一个IP地址段，用于自定义线路的IP解析范围。
	IpSegments *[]string `json:"ip_segments,omitempty"`

	// **参数解释：** 创建时间。 使用UTC+0时间格式，格式为yyyy-MM-dd'T'HH:mm:ss.SSS，例如：2023-01-01T12:00:00.000。 **取值范围：** 不涉及。
	CreatedAt *string `json:"created_at,omitempty"`

	// **参数解释：** 更新时间。 使用UTC+0时间格式，格式为yyyy-MM-dd'T'HH:mm:ss.SSS，例如：2023-01-01T12:00:00.000。 **取值范围：** 不涉及。
	UpdatedAt *string `json:"updated_at,omitempty"`

	// **参数解释：** 资源状态。 **取值范围：** - ACTIVE：正常 - PENDING_CREATE：创建中 - PENDING_UPDATE：更新中 - PENDING_DELETE：删除中 - PENDING_FREEZE：冻结中 - FREEZE：冻结 - ERROR：失败
	Status *string `json:"status,omitempty"`

	// **参数解释：** 自定义线路的描述信息。 **取值范围：** 不涉及。
	Description    *string `json:"description,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o UpdateCustomLineResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateCustomLineResponse struct{}"
	}

	return strings.Join([]string{"UpdateCustomLineResponse", string(data)}, " ")
}
