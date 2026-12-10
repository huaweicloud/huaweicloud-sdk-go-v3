package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DataframeJobMaintenanceQueryRequestBody **参数解释**：下发python job作业的运维SQL请求体。 **约束限制**：不涉及。
type DataframeJobMaintenanceQueryRequestBody struct {

	// **参数解释**：Session的ID。 **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
	SessionId string `json:"session_id"`

	// **参数解释**：运维SQL statement信息。 **约束限制**：不涉及。 **取值范围**：长度为1~10000000个字符。 **默认取值**：不涉及。
	Statement string `json:"statement"`
}

func (o DataframeJobMaintenanceQueryRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DataframeJobMaintenanceQueryRequestBody struct{}"
	}

	return strings.Join([]string{"DataframeJobMaintenanceQueryRequestBody", string(data)}, " ")
}
