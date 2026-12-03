package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeleteAssistAuthConfigRequest 批量删除辅助认证策略请求
type BatchDeleteAssistAuthConfigRequest struct {

	// 要删除的策略ID列表
	ConfigIds *[]string `json:"config_ids,omitempty"`
}

func (o BatchDeleteAssistAuthConfigRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteAssistAuthConfigRequest struct{}"
	}

	return strings.Join([]string{"BatchDeleteAssistAuthConfigRequest", string(data)}, " ")
}
