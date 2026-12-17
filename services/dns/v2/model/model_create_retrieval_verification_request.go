package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateRetrievalVerificationRequest Request Object
type CreateRetrievalVerificationRequest struct {

	// **参数解释：** 域名找回请求ID。 获取方式：通过查询公网域名找回（ShowRetrieval）接口获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Id string `json:"id"`
}

func (o CreateRetrievalVerificationRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateRetrievalVerificationRequest struct{}"
	}

	return strings.Join([]string{"CreateRetrievalVerificationRequest", string(data)}, " ")
}
