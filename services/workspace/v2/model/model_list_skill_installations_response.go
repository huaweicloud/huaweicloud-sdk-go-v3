package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListSkillInstallationsResponse Response Object
type ListSkillInstallationsResponse struct {

	// 总数。
	Total *int32 `json:"total,omitempty"`

	// 安装状态列表项。
	Items *[]SkillInstallationItemVo `json:"items,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ListSkillInstallationsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListSkillInstallationsResponse struct{}"
	}

	return strings.Join([]string{"ListSkillInstallationsResponse", string(data)}, " ")
}
