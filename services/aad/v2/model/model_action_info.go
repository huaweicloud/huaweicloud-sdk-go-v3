package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type ActionInfo struct {

	// 防护动作类型。源限速-其他模式下，不支持人机验证（captcha）和仅记录（log）。 - captcha：人机验证。 - block：阻断。 - dynamic_block：动态阻断。 - log：仅记录。 - js_challenge：JS挑战。
	Category *string `json:"category,omitempty"`

	Detail *DetailInfo `json:"detail,omitempty"`
}

func (o ActionInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ActionInfo struct{}"
	}

	return strings.Join([]string{"ActionInfo", string(data)}, " ")
}
