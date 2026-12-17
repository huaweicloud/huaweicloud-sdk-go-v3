package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RestorePtrReq **参数解释：** 恢复反向解析记录请求，包含待恢复反向解析的域名等信息。 **约束限制：** 不涉及。
type RestorePtrReq struct {

	// **参数解释：** 反向解析记录对应的域名，此处值为null。 **约束限制：** 不涉及。
	Ptrdname *interface{} `json:"ptrdname"`
}

func (o RestorePtrReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RestorePtrReq struct{}"
	}

	return strings.Join([]string{"RestorePtrReq", string(data)}, " ")
}
