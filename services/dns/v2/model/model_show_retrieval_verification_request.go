package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowRetrievalVerificationRequest Request Object
type ShowRetrievalVerificationRequest struct {

	// **参数解释：** 域名找回请求ID。 获取方式：通过查询公网域名找回（ShowRetrieval）接口获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Id string `json:"id"`
}

func (o ShowRetrievalVerificationRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowRetrievalVerificationRequest struct{}"
	}

	return strings.Join([]string{"ShowRetrievalVerificationRequest", string(data)}, " ")
}
