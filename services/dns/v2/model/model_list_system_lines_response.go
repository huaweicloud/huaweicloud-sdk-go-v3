package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListSystemLinesResponse Response Object
type ListSystemLinesResponse struct {

	// **参数解释：** 线路列表。 该字段为数组，每个元素包含线路ID、父线路ID及名称。
	Lines *[]SystemLine `json:"lines,omitempty"`

	Metadata       *Metadata `json:"metadata,omitempty"`
	HttpStatusCode int       `json:"-"`
}

func (o ListSystemLinesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListSystemLinesResponse struct{}"
	}

	return strings.Join([]string{"ListSystemLinesResponse", string(data)}, " ")
}
