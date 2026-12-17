package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RunningResource 已下发作业的工作负载资源量统计
type RunningResource struct {
	Infer *Value `json:"infer,omitempty"`

	Notebook *Value `json:"notebook,omitempty"`

	Train *Value `json:"train,omitempty"`

	WarmUpTask *Value `json:"warmUpTask,omitempty"`

	XInfer *Value `json:"x-infer,omitempty"`

	Rl *Value `json:"rl,omitempty"`

	Sum *Value `json:"sum,omitempty"`
}

func (o RunningResource) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RunningResource struct{}"
	}

	return strings.Join([]string{"RunningResource", string(data)}, " ")
}
