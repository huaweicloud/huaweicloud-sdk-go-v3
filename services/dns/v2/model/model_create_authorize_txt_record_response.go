package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateAuthorizeTxtRecordResponse Response Object
type CreateAuthorizeTxtRecordResponse struct {

	// **参数解释：** 授权请求ID，用于验证公网子域名授权。 **取值范围：** 不涉及。
	Id *string `json:"id,omitempty"`

	// **参数解释：** 待创建的子域名。查询场景下返回已创建授权对应的公网域名，需为已存在的公网域名。 **取值范围：** 不涉及。
	ZoneName *string `json:"zone_name,omitempty"`

	Record *RecordInfo `json:"record,omitempty"`

	// **参数解释：** 授权状态。授权请求创建后为CREATED状态，完成域名验证后变为VERIFIED状态。 **取值范围：** - CREATED：已创建 - VERIFIED：已验证
	Status *string `json:"status,omitempty"`

	// **参数解释：** 子域名所属的二级域名。 **取值范围：** 不涉及。
	SecondLevelZoneName *string `json:"second_level_zone_name,omitempty"`

	// **参数解释：** 创建时间。 使用UTC+0时间格式，格式为yyyy-MM-dd'T'HH:mm:ss.SSS，例如：2023-01-01T12:00:00.000。 **取值范围：** 不涉及。
	CreatedAt *string `json:"created_at,omitempty"`

	// **参数解释：** 更新时间。 使用UTC+0时间格式，格式为yyyy-MM-dd'T'HH:mm:ss.SSS，例如：2023-01-01T12:00:00.000。 **取值范围：** 不涉及。
	UpdatedAt      *string `json:"updated_at,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o CreateAuthorizeTxtRecordResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateAuthorizeTxtRecordResponse struct{}"
	}

	return strings.Join([]string{"CreateAuthorizeTxtRecordResponse", string(data)}, " ")
}
