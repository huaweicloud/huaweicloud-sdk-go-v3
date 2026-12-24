package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchApproveApprovalOpenApiRequest Request Object
type BatchApproveApprovalOpenApiRequest struct {

	// 实例ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
	Instance string `json:"instance"`

	Body *BatchApproveOrdersBody `json:"body,omitempty"`
}

func (o BatchApproveApprovalOpenApiRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchApproveApprovalOpenApiRequest struct{}"
	}

	return strings.Join([]string{"BatchApproveApprovalOpenApiRequest", string(data)}, " ")
}
