package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateHyperGroupRequest Request Object
type CreateHyperGroupRequest struct {
	Body *CreateHyperGroupRequestBody `json:"body,omitempty"`
}

func (o CreateHyperGroupRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateHyperGroupRequest struct{}"
	}

	return strings.Join([]string{"CreateHyperGroupRequest", string(data)}, " ")
}
