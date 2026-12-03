package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchMoveDesktopsResponse Response Object
type BatchMoveDesktopsResponse struct {

	// 异步任务ID。
	JobId *string `json:"job_id,omitempty"`

	// 校验失败的桌面列表。
	FailedDesktops *[]FailedDesktop `json:"failed_desktops,omitempty"`
	HttpStatusCode int              `json:"-"`
}

func (o BatchMoveDesktopsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchMoveDesktopsResponse struct{}"
	}

	return strings.Join([]string{"BatchMoveDesktopsResponse", string(data)}, " ")
}
