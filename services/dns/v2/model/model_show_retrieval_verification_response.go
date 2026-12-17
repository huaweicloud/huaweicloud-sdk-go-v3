package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowRetrievalVerificationResponse Response Object
type ShowRetrievalVerificationResponse struct {

	// **参数解释：** 域名找回请求ID。 **取值范围：** 不涉及。
	Id *string `json:"id,omitempty"`

	// **参数解释：** 域名找回验证状态。 **取值范围：** - PENDING：处理中 - CREATED：已找回
	Status *string `json:"status,omitempty"`

	// **参数解释：** 域名找回请求的最近一次更新时间。 使用UTC+0时间格式，格式为yyyy-MM-dd'T'HH:mm:ss.SSS，例如：2023-01-01T12:00:00.000。 **取值范围：** 不涉及。
	UpdatedAt      *string `json:"updated_at,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ShowRetrievalVerificationResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowRetrievalVerificationResponse struct{}"
	}

	return strings.Join([]string{"ShowRetrievalVerificationResponse", string(data)}, " ")
}
