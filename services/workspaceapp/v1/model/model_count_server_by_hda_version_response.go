package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CountServerByHdaVersionResponse Response Object
type CountServerByHdaVersionResponse struct {

	// HDA版本统计信息列表。
	Statistics     *[]HdaVersionStatistic `json:"statistics,omitempty"`
	HttpStatusCode int                    `json:"-"`
}

func (o CountServerByHdaVersionResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CountServerByHdaVersionResponse struct{}"
	}

	return strings.Join([]string{"CountServerByHdaVersionResponse", string(data)}, " ")
}
