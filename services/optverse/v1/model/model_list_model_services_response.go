package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListModelServicesResponse Response Object
type ListModelServicesResponse struct {

	// 推理服务总数
	Total *int32 `json:"total,omitempty"`

	// 模型服务列表
	Services       *[]ModelServiceRsp `json:"services,omitempty"`
	HttpStatusCode int                `json:"-"`
}

func (o ListModelServicesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListModelServicesResponse struct{}"
	}

	return strings.Join([]string{"ListModelServicesResponse", string(data)}, " ")
}
