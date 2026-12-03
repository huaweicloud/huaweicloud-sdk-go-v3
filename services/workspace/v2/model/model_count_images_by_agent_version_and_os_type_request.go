package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CountImagesByAgentVersionAndOsTypeRequest Request Object
type CountImagesByAgentVersionAndOsTypeRequest struct {
	Body *ImageCountByAgentVersionReq `json:"body,omitempty"`
}

func (o CountImagesByAgentVersionAndOsTypeRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CountImagesByAgentVersionAndOsTypeRequest struct{}"
	}

	return strings.Join([]string{"CountImagesByAgentVersionAndOsTypeRequest", string(data)}, " ")
}
