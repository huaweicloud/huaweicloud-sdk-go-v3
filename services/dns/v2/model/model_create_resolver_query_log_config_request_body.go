package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateResolverQueryLogConfigRequestBody **参数解释：** 创建解析器访问日志配置请求，包含日志组、日志流及关联VPC等信息。 **约束限制：** 不涉及。
type CreateResolverQueryLogConfigRequestBody struct {

	// **参数解释：** 日志组ID。 获取方式：通过云日志服务管理控制台或API获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	LtsGroupId string `json:"lts_group_id"`

	// **参数解释：** 日志流ID。 获取方式：通过云日志服务管理控制台或API获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	LtsTopicId string `json:"lts_topic_id"`

	Vpc *Vpc `json:"vpc"`
}

func (o CreateResolverQueryLogConfigRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateResolverQueryLogConfigRequestBody struct{}"
	}

	return strings.Join([]string{"CreateResolverQueryLogConfigRequestBody", string(data)}, " ")
}
