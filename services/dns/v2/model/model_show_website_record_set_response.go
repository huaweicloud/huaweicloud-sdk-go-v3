package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowWebsiteRecordSetResponse Response Object
type ShowWebsiteRecordSetResponse struct {
	Links *PageLink `json:"links,omitempty"`

	// **参数解释：** 记录集列表信息。该字段为数组，每个元素包含记录集名称等。
	Recordsets *[]ListRecordSets `json:"recordsets,omitempty"`

	Metadata       *Metadata `json:"metadata,omitempty"`
	HttpStatusCode int       `json:"-"`
}

func (o ShowWebsiteRecordSetResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowWebsiteRecordSetResponse struct{}"
	}

	return strings.Join([]string{"ShowWebsiteRecordSetResponse", string(data)}, " ")
}
