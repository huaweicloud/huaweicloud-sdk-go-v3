package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CentralNetworkErInstanceState 实例状态。
type CentralNetworkErInstanceState struct {
	State *CentralNetworkErInstanceStateEnum `json:"state"`
}

func (o CentralNetworkErInstanceState) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CentralNetworkErInstanceState struct{}"
	}

	return strings.Join([]string{"CentralNetworkErInstanceState", string(data)}, " ")
}
