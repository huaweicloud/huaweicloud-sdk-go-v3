package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListJobsRequest Request Object
type ListJobsRequest struct {

	// **参数解释**： 每页返回的个数。  **约束限制**： 不涉及  **取值范围**： 0-2000  **默认取值**： 2000
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**： 上一页最后一条记录的ID。  **约束限制**： - 必须与limit一起使用。 - 不指定时表示查询第一页。 - 该字段不允许为空或无效的ID。  **取值范围**： 不涉及  **默认取值**： 不涉及
	Marker *string `json:"marker,omitempty"`

	// **参数解释**： 是否反向查询。  **约束限制**： - 必须与limit一起使用。 - 当page_reverse=true时，若要查询上一页，marker取值为当前页返回值的previous_marker。  **取值范围**： - true：查询上一页。 - false：查询下一页。  **默认取值**： false
	PageReverse *bool `json:"page_reverse,omitempty"`

	// **参数解释**： 任务ID。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	JobId *string `json:"job_id,omitempty"`

	// **参数解释**： 任务类型。  **约束限制**： 不涉及  **取值范围**： - UPGRADE：升级独享型实例任务 - UPGRADE_INIT：升级独享型实例初始化任务，仅在子任务中出现。 - UPGRADE_TRAFFIC_SWITCH：升级独享型实例切流任务，仅在子任务中出现。 - UPGRADE_COMPLETE：升级独享型实例切流完成后处理任务，仅在子任务中出现。 - cloneLoadbalancer：复制负载均衡器任务。 - cloneListener：复制监听器任务。 - batchCreateV2Loadbalancer：批量创建共享型负载均衡器任务。 - batchCreateV3Loadbalancer：批量创建独享型负载均衡器任务。 - batchDeleteLoadbalancer：批量删除负载均衡器任务。 - batchDeleteListener：批量删除监听器任务。  **默认取值**： 不涉及
	JobType *string `json:"job_type,omitempty"`

	// **参数解释**： 任务状态。  **约束限制**： 不涉及  **取值范围**： - INIT：初始状态。 - RUNNING：任务处理中。 - FAIL：任务处理失败。 - SUCCESS：任务处理成功。 - ROLLBACKING：任务正在回退。 - COMPLETE：任务完成。 - ROLLBACK_FAIL：回退失败。 - CANCEL：已取消。  **默认取值**： 不涉及
	Status *string `json:"status,omitempty"`

	// **参数解释**： 任务的错误码。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	ErrorCode *string `json:"error_code,omitempty"`

	// **参数解释**： 资源ID，资源类型包括负载均衡器、监听器等。负载均衡器ID可从查询负载均衡器接口的响应中获取，监听器ID可从查询监听器接口的响应中获取。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	ResourceId *string `json:"resource_id,omitempty"`

	// **参数解释**： 查询任务的开始时间大于等于传入时间的任务。格式：yyyy-MM-dd'T'HH:mm:ss，UTC时间。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	BeginTime *string `json:"begin_time,omitempty"`
}

func (o ListJobsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListJobsRequest struct{}"
	}

	return strings.Join([]string{"ListJobsRequest", string(data)}, " ")
}
