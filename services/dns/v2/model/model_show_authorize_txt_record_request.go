package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowAuthorizeTxtRecordRequest Request Object
type ShowAuthorizeTxtRecordRequest struct {

	// **参数解释：** 待查询的子域名。 **约束限制：** 由多个以点分隔的字符串组成，可包含字母、数字、汉字、中划线，中划线不能在开头或末尾，单个字符串不超过63个字符，域名总长度不超过254个字符。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	ZoneName string `json:"zone_name"`
}

func (o ShowAuthorizeTxtRecordRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowAuthorizeTxtRecordRequest struct{}"
	}

	return strings.Join([]string{"ShowAuthorizeTxtRecordRequest", string(data)}, " ")
}
