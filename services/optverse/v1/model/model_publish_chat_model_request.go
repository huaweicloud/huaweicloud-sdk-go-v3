package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// PublishChatModelRequest Request Object
type PublishChatModelRequest struct {

	// **参数解释**： 对话ID。 **约束限制**： 不涉及 **取值范围**： 仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。 **默认取值**： 不涉及
	ChatId string `json:"chat_id"`

	Body *PublishChatReq `json:"body,omitempty"`
}

func (o PublishChatModelRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "PublishChatModelRequest struct{}"
	}

	return strings.Join([]string{"PublishChatModelRequest", string(data)}, " ")
}
