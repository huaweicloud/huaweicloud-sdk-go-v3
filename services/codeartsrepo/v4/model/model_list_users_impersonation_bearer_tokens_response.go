package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListUsersImpersonationBearerTokensResponse Response Object
type ListUsersImpersonationBearerTokensResponse struct {
	Body           *[]ImpersonationToken `json:"body,omitempty"`
	HttpStatusCode int                   `json:"-"`
}

func (o ListUsersImpersonationBearerTokensResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListUsersImpersonationBearerTokensResponse struct{}"
	}

	return strings.Join([]string{"ListUsersImpersonationBearerTokensResponse", string(data)}, " ")
}
