package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchRejectApprovalOpenApiRequest Request Object
type BatchRejectApprovalOpenApiRequest struct {

	// 实例ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
	Instance string `json:"instance"`

	Body *BatchRejectOrdersBody `json:"body,omitempty"`
}

func (o BatchRejectApprovalOpenApiRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchRejectApprovalOpenApiRequest struct{}"
	}

	return strings.Join([]string{"BatchRejectApprovalOpenApiRequest", string(data)}, " ")
}
