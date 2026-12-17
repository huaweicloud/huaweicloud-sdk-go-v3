package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RestartClusterRequestBody 重启集群请求体，可为空。
type RestartClusterRequestBody struct {
	Restart *RestartClusterAction `json:"restart,omitempty"`
}

func (o RestartClusterRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RestartClusterRequestBody struct{}"
	}

	return strings.Join([]string{"RestartClusterRequestBody", string(data)}, " ")
}
