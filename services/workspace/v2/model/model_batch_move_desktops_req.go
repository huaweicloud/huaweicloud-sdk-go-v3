package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchMoveDesktopsReq 桌面迁移请求体。
type BatchMoveDesktopsReq struct {

	// 桌面id数组，最多支持100。
	DesktopIds []string `json:"desktop_ids"`

	// 目标桌面池ID，必须是静态池。
	TargetPoolId string `json:"target_pool_id"`
}

func (o BatchMoveDesktopsReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchMoveDesktopsReq struct{}"
	}

	return strings.Join([]string{"BatchMoveDesktopsReq", string(data)}, " ")
}
