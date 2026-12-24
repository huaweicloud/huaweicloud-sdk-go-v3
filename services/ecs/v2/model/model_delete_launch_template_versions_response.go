package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteLaunchTemplateVersionsResponse Response Object
type DeleteLaunchTemplateVersionsResponse struct {
	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o DeleteLaunchTemplateVersionsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteLaunchTemplateVersionsResponse struct{}"
	}

	return strings.Join([]string{"DeleteLaunchTemplateVersionsResponse", string(data)}, " ")
}
