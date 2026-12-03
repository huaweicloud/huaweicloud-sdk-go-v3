package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CountServerByHdaVersionRequest Request Object
type CountServerByHdaVersionRequest struct {
	Body *CountServerByHdaVersionReq `json:"body,omitempty"`
}

func (o CountServerByHdaVersionRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CountServerByHdaVersionRequest struct{}"
	}

	return strings.Join([]string{"CountServerByHdaVersionRequest", string(data)}, " ")
}
