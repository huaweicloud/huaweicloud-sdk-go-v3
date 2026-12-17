package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListLineGroupsResponse Response Object
type ListLineGroupsResponse struct {

	// **参数解释：** 线路分组列表。 该字段为数组，每个元素包含线路分组ID、名称及所含线路等信息。
	Linegroups *[]CreateLineGroupsResp `json:"linegroups,omitempty"`

	Metadata       *Metadata `json:"metadata,omitempty"`
	HttpStatusCode int       `json:"-"`
}

func (o ListLineGroupsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListLineGroupsResponse struct{}"
	}

	return strings.Join([]string{"ListLineGroupsResponse", string(data)}, " ")
}
