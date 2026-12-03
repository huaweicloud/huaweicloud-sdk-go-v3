package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowColdVolumeRequest Request Object
type ShowColdVolumeRequest struct {

	// **参数解释：** 实例ID。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	InstanceId string `json:"instance_id"`
}

func (o ShowColdVolumeRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowColdVolumeRequest struct{}"
	}

	return strings.Join([]string{"ShowColdVolumeRequest", string(data)}, " ")
}
