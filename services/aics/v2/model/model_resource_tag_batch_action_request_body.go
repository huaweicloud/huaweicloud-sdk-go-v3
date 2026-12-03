package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ResourceTagBatchActionRequestBody 批量创建或删除资源标签的请求体。
type ResourceTagBatchActionRequestBody struct {

	// **参数解释**: 待操作的标签列表。 **约束限制**: 创建/覆盖场景：每项须包含 key 和 value，标签键不可重复；删除场景：每项须包含 key，value 可省略；单资源用户标签数量上限为 20 个。 **取值范围**: 1~20 个标签。 **默认取值**: 不涉及。
	Tags []TagKv `json:"tags"`
}

func (o ResourceTagBatchActionRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ResourceTagBatchActionRequestBody struct{}"
	}

	return strings.Join([]string{"ResourceTagBatchActionRequestBody", string(data)}, " ")
}
