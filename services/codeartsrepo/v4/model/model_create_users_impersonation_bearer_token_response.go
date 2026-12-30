package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateUsersImpersonationBearerTokenResponse Response Object
type CreateUsersImpersonationBearerTokenResponse struct {

	// **参数解释：** 令牌id。 **取值范围：** 字符串长度不少于1，不超过1000。
	Id *string `json:"id,omitempty"`

	// **参数解释：** 令牌名称。 **取值范围：** 字符串长度不少于1，不超过1000。
	Name *string `json:"name,omitempty"`

	// **参数解释：** 令牌是否失效。
	Revoked *bool `json:"revoked,omitempty"`

	// **参数解释：** 令牌创建时间。 **取值范围：** 字符串长度不少于1，不超过1000。
	CreatedAt *string `json:"created_at,omitempty"`

	// **参数解释：** 令牌权限点。 **取值范围：** 字符串长度不少于1，不超过1000。
	Scopes *string `json:"scopes,omitempty"`

	// **参数解释：** 令牌是否有效。
	Active *bool `json:"active,omitempty"`

	// **参数解释：** 过期时间。 **取值范围：** 字符串长度不少于1，不超过1000。
	ExpiresAt *string `json:"expires_at,omitempty"`

	// **参数解释：** 是否为个人token。
	Impersonation *bool `json:"impersonation,omitempty"`

	// **参数解释：** 令牌。 **取值范围：** 字符串长度不少于1，不超过1000。
	Token *string `json:"token,omitempty"`

	// **参数解释：** 令牌描述。 **取值范围：** 字符串长度不少于1，不超过1000。
	Description    *string `json:"description,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o CreateUsersImpersonationBearerTokenResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateUsersImpersonationBearerTokenResponse struct{}"
	}

	return strings.Join([]string{"CreateUsersImpersonationBearerTokenResponse", string(data)}, " ")
}
