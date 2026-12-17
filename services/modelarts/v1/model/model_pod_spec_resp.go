package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type PodSpecResp struct {

	// **参数解释**：privilege容器镜像tag，存量未重启实例为空。 **取值范围**：不涉及。
	PrivilegeVersion *string `json:"privilege_version,omitempty"`
}

func (o PodSpecResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "PodSpecResp struct{}"
	}

	return strings.Join([]string{"PodSpecResp", string(data)}, " ")
}
