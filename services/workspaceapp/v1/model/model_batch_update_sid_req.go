package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchUpdateSidReq 批量更新服务器SID请求。
type BatchUpdateSidReq struct {

	// 批量请求的服务器ID列表，一次请求数量区间 [1, 20]。
	Items []string `json:"items"`
}

func (o BatchUpdateSidReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchUpdateSidReq struct{}"
	}

	return strings.Join([]string{"BatchUpdateSidReq", string(data)}, " ")
}
