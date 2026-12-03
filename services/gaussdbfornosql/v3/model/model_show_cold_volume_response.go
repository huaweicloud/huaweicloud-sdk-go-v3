package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowColdVolumeResponse Response Object
type ShowColdVolumeResponse struct {

	// **参数解释：** 冷数据存储总大小，单位：GB。 **取值范围：** 不涉及。
	TotalSize *string `json:"total_size,omitempty"`

	// **参数解释：** 冷数据存储已使用大小，单位：GB。 **取值范围：** 不涉及。
	UsedSize       *string `json:"used_size,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ShowColdVolumeResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowColdVolumeResponse struct{}"
	}

	return strings.Join([]string{"ShowColdVolumeResponse", string(data)}, " ")
}
