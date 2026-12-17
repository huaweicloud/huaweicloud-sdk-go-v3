package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteCustomLineRequest Request Object
type DeleteCustomLineRequest struct {

	// **参数解释：** 自定义线路ID。 获取方式：通过查询自定义线路（ListCustomLine）接口获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	LineId string `json:"line_id"`
}

func (o DeleteCustomLineRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteCustomLineRequest struct{}"
	}

	return strings.Join([]string{"DeleteCustomLineRequest", string(data)}, " ")
}
