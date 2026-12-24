package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateLaunchTemplateVersionResponse Response Object
type CreateLaunchTemplateVersionResponse struct {
	VersionNumber *int32 `json:"version_number,omitempty"`

	VersionId *string `json:"version_id,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o CreateLaunchTemplateVersionResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateLaunchTemplateVersionResponse struct{}"
	}

	return strings.Join([]string{"CreateLaunchTemplateVersionResponse", string(data)}, " ")
}
