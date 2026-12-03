package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListSkillInstallationEventsResponse Response Object
type ListSkillInstallationEventsResponse struct {

	// 总数。
	Total *int32 `json:"total,omitempty"`

	// 安装事件流水列表项。
	Items *[]SkillInstallationEventItemVo `json:"items,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ListSkillInstallationEventsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListSkillInstallationEventsResponse struct{}"
	}

	return strings.Join([]string{"ListSkillInstallationEventsResponse", string(data)}, " ")
}
