package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListPublicZoneLinesResponse Response Object
type ListPublicZoneLinesResponse struct {
	Links *PageLink `json:"links,omitempty"`

	// **参数解释：** 查询公网域名的线路列表响应。 该字段为数组，每个元素包含线路、线路名称及创建时间。
	Lines *[]PublicZoneLines `json:"lines,omitempty"`

	Metadata       *Metadata `json:"metadata,omitempty"`
	HttpStatusCode int       `json:"-"`
}

func (o ListPublicZoneLinesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListPublicZoneLinesResponse struct{}"
	}

	return strings.Join([]string{"ListPublicZoneLinesResponse", string(data)}, " ")
}
