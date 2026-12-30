package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// SupplementDayInstance 作业实例信息。
type SupplementDayInstance struct {

	// **参数解释**： 作业实例ID。 **取值范围**： 不涉及。
	Id *int64 `json:"id,omitempty"`

	// **参数解释**： 作业实例状态。 **取值范围**： - running：运行中 - success：运行成功 - fail：运行失败 - waiting：等待运行 - manual-stop：取消 - pause：暂停 - freeze：冻结 - running-exception：运行异常 - skip-by-depend：跳过
	Status *string `json:"status,omitempty"`

	// **参数解释**： 作业ID。 **取值范围**： 不涉及。
	TaskId *int64 `json:"task_id,omitempty"`

	// **参数解释**： 作业名称。 **取值范围**： 不涉及。
	TaskName *string `json:"task_name,omitempty"`

	// **参数解释**： 作业实例计划执行时间，13位毫秒时间戳。 **取值范围**： 13位毫秒时间戳。
	PlanTime *int64 `json:"plan_time,omitempty"`

	// **参数解释**： 作业实例提交时间，13位毫秒时间戳。 **取值范围**： 13位毫秒时间戳。
	SubmitTime *int64 `json:"submit_time,omitempty"`

	// **参数解释**： 作业实例实际执行开始时间，13位毫秒时间戳。未开始时不返回该字段。 **取值范围**： 13位毫秒时间戳。
	StartTime *int64 `json:"start_time,omitempty"`

	// **参数解释**： 作业实例实际执行结束时间，13位毫秒时间戳。未结束时该键不返回。 **取值范围**： 13位毫秒时间戳。
	EndTime *int64 `json:"end_time,omitempty"`

	// **参数解释**： 失败节点数。 **取值范围**： 大于等于0的整数。
	ErrorJobCount *int32 `json:"error_job_count,omitempty"`

	// **参数解释**： 调度类型。 **取值范围**： 5表示补数据调度。
	ScheduType *int32 `json:"schedu_type,omitempty"`

	// **参数解释**： 作业实例版本。 **取值范围**： 不涉及。
	Version *int32 `json:"version,omitempty"`

	// **参数解释**： 作业实例是否为强制成功。 **取值范围**： true、false。
	ForceSuccess *bool `json:"force_success,omitempty"`

	// **参数解释**： 作业实例是否为忽略失败成功。 **取值范围**： true、false。
	IgnoreSuccess *bool `json:"ignore_success,omitempty"`
}

func (o SupplementDayInstance) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SupplementDayInstance struct{}"
	}

	return strings.Join([]string{"SupplementDayInstance", string(data)}, " ")
}
