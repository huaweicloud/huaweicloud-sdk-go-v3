package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeleteZonesRequestBody **参数解释：** 批量删除域名请求，包含待删除域名的类型及域名ID列表。 **约束限制：** 不涉及。
type BatchDeleteZonesRequestBody struct {

	// **参数解释：** 待删除域名的类型。 **约束限制：** 不涉及。 **取值范围：** - public：公网域名 - private：内网域名  **默认取值：** 不涉及。
	ZoneType string `json:"zone_type"`

	// **参数解释：** 待删除域名ID列表。该字段为字符串数组，每个元素为一个域名ID。 获取方式：通过查询公网域名列表（ListPublicZones）或内网域名列表（ListPrivateZones）接口获取。 **约束限制：** 最多支持50个。
	ZoneIds []string `json:"zone_ids"`
}

func (o BatchDeleteZonesRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteZonesRequestBody struct{}"
	}

	return strings.Join([]string{"BatchDeleteZonesRequestBody", string(data)}, " ")
}
