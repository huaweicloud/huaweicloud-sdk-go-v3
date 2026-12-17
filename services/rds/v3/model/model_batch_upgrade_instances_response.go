package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchUpgradeInstancesResponse Response Object
type BatchUpgradeInstancesResponse struct {

	// 批量升级任务ID。
	JobId *string `json:"job_id,omitempty"`

	// 下发失败的实例列表；成功的实例不会出现在 records 中。
	Records        *[]BatchUpgradeErrorResponse `json:"records,omitempty"`
	HttpStatusCode int                          `json:"-"`
}

func (o BatchUpgradeInstancesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchUpgradeInstancesResponse struct{}"
	}

	return strings.Join([]string{"BatchUpgradeInstancesResponse", string(data)}, " ")
}
