package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListSoftwareResponse Response Object
type ListSoftwareResponse struct {
	PageInfo *PageInfo `json:"page_info,omitempty"`

	// **参数解释**: 软件列表。 **取值范围**: 不涉及。
	Software       *[]Software `json:"software,omitempty"`
	HttpStatusCode int         `json:"-"`
}

func (o ListSoftwareResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListSoftwareResponse struct{}"
	}

	return strings.Join([]string{"ListSoftwareResponse", string(data)}, " ")
}
