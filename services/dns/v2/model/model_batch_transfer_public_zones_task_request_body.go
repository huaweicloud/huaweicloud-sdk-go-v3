package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchTransferPublicZonesTaskRequestBody **参数解释：** 批量转移公网域名任务请求，包含域名列表及目标用户信息。 **约束限制：** 不涉及。
type BatchTransferPublicZonesTaskRequestBody struct {

	// **参数解释：** 域名。 该字段为字符串数组，每个元素为一个待转移的公网域名名称。 **约束限制：** 不涉及。
	ZoneNames []string `json:"zone_names"`

	// **参数解释：** 对方账号ID。 获取方式：通过IAM服务查询用户列表接口获取，或联系对方账号获取其账号ID。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	TargetUser string `json:"target_user"`
}

func (o BatchTransferPublicZonesTaskRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchTransferPublicZonesTaskRequestBody struct{}"
	}

	return strings.Join([]string{"BatchTransferPublicZonesTaskRequestBody", string(data)}, " ")
}
