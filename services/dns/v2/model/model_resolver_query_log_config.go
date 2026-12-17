package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type ResolverQueryLogConfig struct {

	// **参数解释：** 解析器访问日志的ID，用于唯一标识解析器访问日志配置，可用于后续的查询、更新或删除操作。 **取值范围：** 不涉及。
	Id *string `json:"id,omitempty"`

	// **参数解释：** 日志组ID。用于在日志服务LTS中标识日志组，解析器访问日志存储在该日志组下。 **取值范围：** 不涉及。
	LtsGroupId *string `json:"lts_group_id,omitempty"`

	// **参数解释：** 日志流ID。用于在日志服务LTS中标识日志流，解析器访问日志存储在该日志流下。 **取值范围：** 不涉及。
	LtsTopicId *string `json:"lts_topic_id,omitempty"`

	// **参数解释：** 关联的VPC ID列表，返回已关联到此解析器访问日志配置的所有VPC ID。 该字段为字符串数组，每个元素为一个VPC ID。
	VpcIds *[]string `json:"vpc_ids,omitempty"`
}

func (o ResolverQueryLogConfig) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ResolverQueryLogConfig struct{}"
	}

	return strings.Join([]string{"ResolverQueryLogConfig", string(data)}, " ")
}
