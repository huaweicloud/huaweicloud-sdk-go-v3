package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateRecordSetWithBatchLinesRequest Request Object
type CreateRecordSetWithBatchLinesRequest struct {

	// **参数解释：** 域名ID。 获取方式：通过查询公网域名列表（ListPublicZones）或内网域名列表（ListPrivateZones）接口获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	ZoneId string `json:"zone_id"`

	Body *CreateRSetBatchLinesReq `json:"body,omitempty"`
}

func (o CreateRecordSetWithBatchLinesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateRecordSetWithBatchLinesRequest struct{}"
	}

	return strings.Join([]string{"CreateRecordSetWithBatchLinesRequest", string(data)}, " ")
}
