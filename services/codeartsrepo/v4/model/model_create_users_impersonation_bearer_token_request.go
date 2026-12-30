package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateUsersImpersonationBearerTokenRequest Request Object
type CreateUsersImpersonationBearerTokenRequest struct {
	Body *TokenParams `json:"body,omitempty"`
}

func (o CreateUsersImpersonationBearerTokenRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateUsersImpersonationBearerTokenRequest struct{}"
	}

	return strings.Join([]string{"CreateUsersImpersonationBearerTokenRequest", string(data)}, " ")
}
