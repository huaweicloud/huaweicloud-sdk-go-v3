package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListBatchOperationTasksResponse Response Object
type ListBatchOperationTasksResponse struct {

	// **参数解释：** 批量操作任务列表。 该字段为数组，每个元素包含批量任务ID、类型及状态等。
	Tasks *[]ListBatchOperationTasksItem `json:"tasks,omitempty"`

	Metadata       *Metadata `json:"metadata,omitempty"`
	HttpStatusCode int       `json:"-"`
}

func (o ListBatchOperationTasksResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListBatchOperationTasksResponse struct{}"
	}

	return strings.Join([]string{"ListBatchOperationTasksResponse", string(data)}, " ")
}
