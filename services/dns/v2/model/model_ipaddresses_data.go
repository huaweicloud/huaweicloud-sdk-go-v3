package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type IpaddressesData struct {

	// **参数解释：** 资源状态。 **取值范围：** - ACTIVE：正常 - PENDING_CREATE：创建中 - PENDING_DELETE：删除中 - ERROR：失败
	Status *string `json:"status,omitempty"`

	// **参数解释：** 终端节点的ID。 **取值范围：** 不涉及。
	Id *string `json:"id,omitempty"`

	// **参数解释：** IP地址信息。 **取值范围：** 不涉及。
	Ip *string `json:"ip,omitempty"`

	// **参数解释：** 创建时间。 使用UTC+0时间格式，格式为yyyy-MM-dd'T'HH:mm:ss.SSS，例如：2023-01-01T12:00:00.000。 **取值范围：** 不涉及。
	CreateTime *string `json:"create_time,omitempty"`

	// **参数解释：** 更新时间。 使用UTC+0时间格式，格式为yyyy-MM-dd'T'HH:mm:ss.SSS，例如：2023-01-01T12:00:00.000。 **取值范围：** 不涉及。
	UpdateTime *string `json:"update_time,omitempty"`

	// **参数解释：** IPv4子网ID。 **取值范围：** 不涉及。
	SubnetId *string `json:"subnet_id,omitempty"`

	// **参数解释：** 错误信息。 **取值范围：** 不涉及。
	ErrorInfo *string `json:"error_info,omitempty"`
}

func (o IpaddressesData) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "IpaddressesData struct{}"
	}

	return strings.Join([]string{"IpaddressesData", string(data)}, " ")
}
