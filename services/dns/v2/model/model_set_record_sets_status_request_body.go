package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// SetRecordSetsStatusRequestBody **参数解释：** 设置记录集状态请求，包含待设置的记录集状态。 **约束限制：** 不涉及。
type SetRecordSetsStatusRequestBody struct {

	// **参数解释：** 解析记录状态。 **约束限制：** 不涉及。 **取值范围：** - ENABLE：启用解析 - DISABLE：暂停解析  **默认取值：** 不涉及。
	Status string `json:"status"`
}

func (o SetRecordSetsStatusRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SetRecordSetsStatusRequestBody struct{}"
	}

	return strings.Join([]string{"SetRecordSetsStatusRequestBody", string(data)}, " ")
}
