package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowDnssecConfigRequest Request Object
type ShowDnssecConfigRequest struct {

	// **参数解释：** 公网域名的ID。 获取方式：通过查询公网域名列表（ListPublicZones）接口获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	ZoneId string `json:"zone_id"`
}

func (o ShowDnssecConfigRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowDnssecConfigRequest struct{}"
	}

	return strings.Join([]string{"ShowDnssecConfigRequest", string(data)}, " ")
}
