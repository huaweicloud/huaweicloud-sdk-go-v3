package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CountImagesByAgentVersionAndOsTypeResponse Response Object
type CountImagesByAgentVersionAndOsTypeResponse struct {

	// 统计结果列表。
	Items          *[]ImageCountByAgentVersion `json:"items,omitempty"`
	HttpStatusCode int                         `json:"-"`
}

func (o CountImagesByAgentVersionAndOsTypeResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CountImagesByAgentVersionAndOsTypeResponse struct{}"
	}

	return strings.Join([]string{"CountImagesByAgentVersionAndOsTypeResponse", string(data)}, " ")
}
