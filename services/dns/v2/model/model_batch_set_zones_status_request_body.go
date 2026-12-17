package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchSetZonesStatusRequestBody **参数解释：** 批量设置域名状态请求，包含待设置的域名状态及域名ID列表。 **约束限制：** 不涉及。
type BatchSetZonesStatusRequestBody struct {

	// **参数解释：** 待设置域名状态。 **约束限制：** 不涉及。 **取值范围：** - DISABLE：暂停解析 - ENABLE：启用解析  **默认取值：** 不涉及。
	Status string `json:"status"`

	// **参数解释：** 待设置域名ID列表。该字段为字符串数组，每个元素为一个域名ID。 获取方式：通过查询公网域名列表（ListPublicZones）或内网域名列表（ListPrivateZones）接口获取。 **约束限制：** 最多支持50个。
	ZoneIds []string `json:"zone_ids"`
}

func (o BatchSetZonesStatusRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchSetZonesStatusRequestBody struct{}"
	}

	return strings.Join([]string{"BatchSetZonesStatusRequestBody", string(data)}, " ")
}
