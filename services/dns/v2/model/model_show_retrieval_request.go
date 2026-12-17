package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowRetrievalRequest Request Object
type ShowRetrievalRequest struct {

	// **参数解释：** 待查询找回的公网域名。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Name string `json:"name"`
}

func (o ShowRetrievalRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowRetrievalRequest struct{}"
	}

	return strings.Join([]string{"ShowRetrievalRequest", string(data)}, " ")
}
