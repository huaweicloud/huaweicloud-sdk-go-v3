package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// VolumeUpdateRequest 数据存储更新请求体
type VolumeUpdateRequest struct {

	// **参数解释**：挂载参数列表。 **约束限制**：相同文件系统（OBS桶/并行文件系统/SFS Turbo）的工作目录挂载和扩展存储挂载点，挂载参数必须一致 **取值范围**：不涉及。 **默认取值**：空。
	MountOptions *[]string `json:"mount_options,omitempty"`
}

func (o VolumeUpdateRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "VolumeUpdateRequest struct{}"
	}

	return strings.Join([]string{"VolumeUpdateRequest", string(data)}, " ")
}
