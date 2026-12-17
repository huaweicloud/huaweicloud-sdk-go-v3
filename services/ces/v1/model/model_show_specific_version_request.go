package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowSpecificVersionRequest Request Object
type ShowSpecificVersionRequest struct {

	// **参数解释**： API版本号。 **约束限制**： 不涉及 **取值范围**： 长度为0到10的字符串，例如:V1.0。 **默认取值**： 不涉及
	ApiVersion string `json:"api_version"`
}

func (o ShowSpecificVersionRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowSpecificVersionRequest struct{}"
	}

	return strings.Join([]string{"ShowSpecificVersionRequest", string(data)}, " ")
}
