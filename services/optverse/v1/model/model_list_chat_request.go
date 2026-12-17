package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListChatRequest Request Object
type ListChatRequest struct {

	// **参数解释**： 限制量，单次查询总量。 **约束限制**： 不涉及 **取值范围**： 取值范围[1,1000]。 **默认取值**： 100
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**： 偏移量，查询起始偏移。 **约束限制**： 不涉及 **取值范围**： 取值范围[0,100000000]。 **默认取值**： 0
	Offset *int32 `json:"offset,omitempty"`

	// **参数解释**： 排序规则。 **约束限制**： 不涉及 **取值范围**： - DESC：降序。 - ASC：升序。 **默认取值**： DESC
	SortDir *ListChatRequestSortDir `json:"sort_dir,omitempty"`

	// **参数解释**： 对话名称，支持模糊搜索。 **约束限制**： 不涉及 **取值范围**： 取值范围为[1-500]个字符。 **默认取值**： 不涉及
	Title *string `json:"title,omitempty"`

	// **参数解释**： 对话名称，支持模糊搜索。 **约束限制**： 不涉及 **取值范围**： * optverse：天筹工具链 * predict：预测工具链 * demand：需求助手 **默认取值**： 不涉及
	AgentType *ListChatRequestAgentType `json:"agent_type,omitempty"`

	// **参数解释**： 领域类型，仅agent_type为optverse时生效。 **约束限制**： 不涉及 **取值范围**： * production-planning：生产计划 * sequence-planning：生产排程 * vrp：运输计划 * optverse：通用数学规划 **默认取值**： optverse
	DomainType *string `json:"domain_type,omitempty"`

	// **参数解释**： 筛选起始时间，按对话创建时间（create_time）过滤，包含边界。 **约束限制**： 不涉及 **取值范围**： Unix时间戳（秒级），例如：1789991522。 **默认取值**： 不涉及
	StartTime *string `json:"start_time,omitempty"`

	// **参数解释**： 筛选结束时间，按对话创建时间（create_time）过滤，包含边界。 **约束限制**： 不涉及 **取值范围**： Unix时间戳（秒级），例如：1789991522。 **默认取值**： 不涉及
	EndTime *string `json:"end_time,omitempty"`
}

func (o ListChatRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListChatRequest struct{}"
	}

	return strings.Join([]string{"ListChatRequest", string(data)}, " ")
}

type ListChatRequestSortDir struct {
	value string
}

type ListChatRequestSortDirEnum struct {
	ASC  ListChatRequestSortDir
	DESC ListChatRequestSortDir
}

func GetListChatRequestSortDirEnum() ListChatRequestSortDirEnum {
	return ListChatRequestSortDirEnum{
		ASC: ListChatRequestSortDir{
			value: "asc",
		},
		DESC: ListChatRequestSortDir{
			value: "desc",
		},
	}
}

func (c ListChatRequestSortDir) Value() string {
	return c.value
}

func (c ListChatRequestSortDir) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListChatRequestSortDir) UnmarshalJSON(b []byte) error {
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

type ListChatRequestAgentType struct {
	value string
}

type ListChatRequestAgentTypeEnum struct {
	OPTVERSE ListChatRequestAgentType
	PREDICT  ListChatRequestAgentType
	DEMAND   ListChatRequestAgentType
}

func GetListChatRequestAgentTypeEnum() ListChatRequestAgentTypeEnum {
	return ListChatRequestAgentTypeEnum{
		OPTVERSE: ListChatRequestAgentType{
			value: "optverse",
		},
		PREDICT: ListChatRequestAgentType{
			value: "predict",
		},
		DEMAND: ListChatRequestAgentType{
			value: "demand",
		},
	}
}

func (c ListChatRequestAgentType) Value() string {
	return c.value
}

func (c ListChatRequestAgentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListChatRequestAgentType) UnmarshalJSON(b []byte) error {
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
