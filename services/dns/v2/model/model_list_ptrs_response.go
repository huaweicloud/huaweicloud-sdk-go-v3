package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListPtrsResponse Response Object
type ListPtrsResponse struct {

	// **参数解释：** 反向解析列表。 该字段为数组，每个元素包含弹性公网IP的ID、反向解析记录域名及状态等。
	Floatingips *[]FloatingIpsPtr `json:"floatingips,omitempty"`

	Links *PageLink `json:"links,omitempty"`

	Metadata       *Metadata `json:"metadata,omitempty"`
	HttpStatusCode int       `json:"-"`
}

func (o ListPtrsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListPtrsResponse struct{}"
	}

	return strings.Join([]string{"ListPtrsResponse", string(data)}, " ")
}
