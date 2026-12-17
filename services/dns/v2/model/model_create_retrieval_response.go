package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateRetrievalResponse Response Object
type CreateRetrievalResponse struct {

	// **参数解释：** 域名找回请求ID。 **取值范围：** 不涉及。
	Id *string `json:"id,omitempty"`

	// **参数解释：** 待找回的公网域名。 **取值范围：** 不涉及。
	ZoneName *string `json:"zone_name,omitempty"`

	Record *RecordInfo `json:"record,omitempty"`

	// **参数解释：** 域名找回状态。 **取值范围：** - PENDING：处理中 - VERIFIED：已验证 - CREATED：已找回 - EXPIRED：已失效
	Status *string `json:"status,omitempty"`

	// **参数解释：** 域名找回请求的创建时间。 使用UTC+0时间格式，格式为yyyy-MM-dd'T'HH:mm:ss.SSS，例如：2023-01-01T12:00:00.000。 **取值范围：** 不涉及。
	CreatedAt *string `json:"created_at,omitempty"`

	// **参数解释：** 域名找回请求的最近一次更新时间。 使用UTC+0时间格式，格式为yyyy-MM-dd'T'HH:mm:ss.SSS，例如：2023-01-01T12:00:00.000。 **取值范围：** 不涉及。
	UpdatedAt      *string `json:"updated_at,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o CreateRetrievalResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateRetrievalResponse struct{}"
	}

	return strings.Join([]string{"CreateRetrievalResponse", string(data)}, " ")
}
