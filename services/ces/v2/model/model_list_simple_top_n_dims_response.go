package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListSimpleTopNDimsResponse Response Object
type ListSimpleTopNDimsResponse struct {

	// **参数解释**： TopN指标的维度信息。
	Top            *[]SimpleTopNDimItem `json:"top,omitempty"`
	HttpStatusCode int                  `json:"-"`
}

func (o ListSimpleTopNDimsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListSimpleTopNDimsResponse struct{}"
	}

	return strings.Join([]string{"ListSimpleTopNDimsResponse", string(data)}, " ")
}
