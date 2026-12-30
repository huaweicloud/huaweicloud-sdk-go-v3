package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListTrustServiceStatusRequest Request Object
type ListTrustServiceStatusRequest struct {

	// **参数解释**: 如果正在使用临时安全凭据，则此 header 是必需的，该值是临时安全凭据的安全令牌（会话令牌）。通过IAM服务的获取临时访问密钥接口获取临时安全凭据。 **约束限制**: 不涉及 **取值范围**: 不涉及字符类型限制。 最小长度0、最大长度32768。 **默认取值**: 不涉及
	XSecurityToken *string `json:"X-Security-Token,omitempty"`
}

func (o ListTrustServiceStatusRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListTrustServiceStatusRequest struct{}"
	}

	return strings.Join([]string{"ListTrustServiceStatusRequest", string(data)}, " ")
}
