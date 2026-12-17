package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowBatchCreateRecordSetsTaskResponse Response Object
type ShowBatchCreateRecordSetsTaskResponse struct {

	// **参数解释：** 批量创建记录集任务的ID。 **取值范围：** 不涉及。
	TaskId *string `json:"task_id,omitempty"`

	// **参数解释：** 任务状态。 **取值范围：** - PENDING：处理中 - DONE：已完成
	Status *string `json:"status,omitempty"`

	// **参数解释：** 任务的创建时间。 使用UTC+0时间格式，格式为yyyy-MM-dd'T'HH:mm:ss.SSS，例如：2023-01-01T12:00:00.000。 **取值范围：** 不涉及。
	CreatedAt *string `json:"created_at,omitempty"`

	// **参数解释：** 任务的更新时间。 使用UTC+0时间格式，格式为yyyy-MM-dd'T'HH:mm:ss.SSS，例如：2023-01-01T12:00:00.000。 **取值范围：** 不涉及。
	UpdatedAt *string `json:"updated_at,omitempty"`

	// **参数解释：** 批量创建记录集的总数。 **取值范围：** 不涉及。
	TotalCount *int32 `json:"total_count,omitempty"`

	// **参数解释：** 记录集创建成功的数量。 **取值范围：** 不涉及。
	SuccessCount *int32 `json:"success_count,omitempty"`

	// **参数解释：** 记录集创建失败的数量。 **取值范围：** 不涉及。
	ErrorCount *int32 `json:"error_count,omitempty"`

	// **参数解释：** 记录集创建失败的条目。 该字段为数组，每个元素包含创建失败的记录集、错误码及错误信息等。
	ErrorItems     *[]ShowBatchCreateRecordSetsTaskErrorItem `json:"error_items,omitempty"`
	HttpStatusCode int                                       `json:"-"`
}

func (o ShowBatchCreateRecordSetsTaskResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowBatchCreateRecordSetsTaskResponse struct{}"
	}

	return strings.Join([]string{"ShowBatchCreateRecordSetsTaskResponse", string(data)}, " ")
}
