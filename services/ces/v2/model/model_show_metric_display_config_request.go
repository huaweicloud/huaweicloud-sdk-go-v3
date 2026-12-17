package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowMetricDisplayConfigRequest Request Object
type ShowMetricDisplayConfigRequest struct {

	// **参数解释** 命名空间。 **约束限制** 不涉及 **取值范围** 格式为service.item，service和item以点号拼接组成。 以字母（大写或小写）开头，后面可以跟零个或多个字母（大写或小写）、数字、下划线（_），长度为[3,32]个字符。 **默认取值** 不涉及
	Namespace string `json:"namespace"`
}

func (o ShowMetricDisplayConfigRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowMetricDisplayConfigRequest struct{}"
	}

	return strings.Join([]string{"ShowMetricDisplayConfigRequest", string(data)}, " ")
}
