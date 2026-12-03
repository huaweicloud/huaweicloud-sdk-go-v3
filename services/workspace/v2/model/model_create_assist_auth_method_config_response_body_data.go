package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateAssistAuthMethodConfigResponseBodyData 响应数据
type CreateAssistAuthMethodConfigResponseBodyData struct {

	// 策略 ID
	ConfigId *string `json:"config_id,omitempty"`
}

func (o CreateAssistAuthMethodConfigResponseBodyData) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateAssistAuthMethodConfigResponseBodyData struct{}"
	}

	return strings.Join([]string{"CreateAssistAuthMethodConfigResponseBodyData", string(data)}, " ")
}
