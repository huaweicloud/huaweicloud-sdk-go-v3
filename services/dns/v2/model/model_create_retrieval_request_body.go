package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateRetrievalRequestBody **参数解释：** 创建公网域名找回请求，包含待找回的域名及记录等信息。 **约束限制：** 不涉及。
type CreateRetrievalRequestBody struct {

	// **参数解释：** 待找回的公网域名。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	ZoneName *string `json:"zone_name,omitempty"`
}

func (o CreateRetrievalRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateRetrievalRequestBody struct{}"
	}

	return strings.Join([]string{"CreateRetrievalRequestBody", string(data)}, " ")
}
