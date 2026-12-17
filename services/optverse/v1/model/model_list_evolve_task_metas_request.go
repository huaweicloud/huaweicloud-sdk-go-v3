package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListEvolveTaskMetasRequest Request Object
type ListEvolveTaskMetasRequest struct {

	// **参数解释**： 排序规则，目前默认创建时间降序。 **约束限制**： 不涉及 **取值范围**： - DESC：降序 - ASC：升序 **默认取值**： DESC
	SortDir *ListEvolveTaskMetasRequestSortDir `json:"sort_dir,omitempty"`

	// **参数解释**： 关联的算法设计项目。 **约束限制**： 不涉及 **取值范围**： 不涉及 **默认取值**： 不涉及
	AlgorithmId string `json:"algorithm_id"`

	// **参数解释**： 任务名称。 **约束限制**： 不涉及 **取值范围**： 不涉及 **默认取值**： 不涉及
	TaskName *string `json:"task_name,omitempty"`

	// **参数解释**： 任务状态列表。 **约束限制**： 不涉及 **取值范围**： - DRAFT：草稿 - PENDING：初始化 - RUNNING：运行中 - FINISHED：已完成 - STOPPED：已停止 - FAILED：失败 **默认取值**： 不涉及
	StatusList *[]ListEvolveTaskMetasRequestStatusList `json:"status_list,omitempty"`

	// **参数解释**： 用户名。 **约束限制**： 不涉及 **取值范围**： 不涉及 **默认取值**： 不涉及
	UserName *string `json:"user_name,omitempty"`

	// **参数解释**： 限制量，单次查询总量，必须由数字组成，默认为100，取值范围[1,1000]。 **约束限制**： 不涉及 **取值范围**： [1,1000] **默认取值**： 100
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**： 偏移量，查询起始偏移，必须由数字组成，默认为0，取值范围[0,100000000]。 **约束限制**： 不涉及 **取值范围**： [0,100000000] **默认取值**： 0
	Offset *int32 `json:"offset,omitempty"`
}

func (o ListEvolveTaskMetasRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListEvolveTaskMetasRequest struct{}"
	}

	return strings.Join([]string{"ListEvolveTaskMetasRequest", string(data)}, " ")
}

type ListEvolveTaskMetasRequestSortDir struct {
	value string
}

type ListEvolveTaskMetasRequestSortDirEnum struct {
	ASC  ListEvolveTaskMetasRequestSortDir
	DESC ListEvolveTaskMetasRequestSortDir
}

func GetListEvolveTaskMetasRequestSortDirEnum() ListEvolveTaskMetasRequestSortDirEnum {
	return ListEvolveTaskMetasRequestSortDirEnum{
		ASC: ListEvolveTaskMetasRequestSortDir{
			value: "asc",
		},
		DESC: ListEvolveTaskMetasRequestSortDir{
			value: "desc",
		},
	}
}

func (c ListEvolveTaskMetasRequestSortDir) Value() string {
	return c.value
}

func (c ListEvolveTaskMetasRequestSortDir) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListEvolveTaskMetasRequestSortDir) UnmarshalJSON(b []byte) error {
	myConverter := converter.StringConverterFactory("string")
	if myConverter == nil {
		return errors.New("unsupported StringConverter type: string")
	}

	interf, err := myConverter.CovertStringToInterface(strings.Trim(string(b[:]), "\""))
	if err != nil {
		return err
	}

	if val, ok := interf.(string); ok {
		c.value = val
		return nil
	} else {
		return errors.New("convert enum data to string error")
	}
}

type ListEvolveTaskMetasRequestStatusList struct {
	value string
}

type ListEvolveTaskMetasRequestStatusListEnum struct {
	DRAFT    ListEvolveTaskMetasRequestStatusList
	PENDING  ListEvolveTaskMetasRequestStatusList
	RUNNING  ListEvolveTaskMetasRequestStatusList
	STOPPED  ListEvolveTaskMetasRequestStatusList
	FINISHED ListEvolveTaskMetasRequestStatusList
	FAILED   ListEvolveTaskMetasRequestStatusList
}

func GetListEvolveTaskMetasRequestStatusListEnum() ListEvolveTaskMetasRequestStatusListEnum {
	return ListEvolveTaskMetasRequestStatusListEnum{
		DRAFT: ListEvolveTaskMetasRequestStatusList{
			value: "DRAFT",
		},
		PENDING: ListEvolveTaskMetasRequestStatusList{
			value: "PENDING",
		},
		RUNNING: ListEvolveTaskMetasRequestStatusList{
			value: "RUNNING",
		},
		STOPPED: ListEvolveTaskMetasRequestStatusList{
			value: "STOPPED",
		},
		FINISHED: ListEvolveTaskMetasRequestStatusList{
			value: "FINISHED",
		},
		FAILED: ListEvolveTaskMetasRequestStatusList{
			value: "FAILED",
		},
	}
}

func (c ListEvolveTaskMetasRequestStatusList) Value() string {
	return c.value
}

func (c ListEvolveTaskMetasRequestStatusList) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListEvolveTaskMetasRequestStatusList) UnmarshalJSON(b []byte) error {
	myConverter := converter.StringConverterFactory("string")
	if myConverter == nil {
		return errors.New("unsupported StringConverter type: string")
	}

	interf, err := myConverter.CovertStringToInterface(strings.Trim(string(b[:]), "\""))
	if err != nil {
		return err
	}

	if val, ok := interf.(string); ok {
		c.value = val
		return nil
	} else {
		return errors.New("convert enum data to string error")
	}
}
