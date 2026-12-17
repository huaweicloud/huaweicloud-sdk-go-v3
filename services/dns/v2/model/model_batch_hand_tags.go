package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchHandTags **参数解释：** 批量操作标签请求体，包含待操作的标签列表及操作类型。 **约束限制：** 不涉及。
type BatchHandTags struct {

	// **参数解释：** 标签列表。 该字段为数组，每个元素包含标签键和标签值，用于资源标签的分类管理与筛选。 **约束限制：** 删除时tags结构体不能缺失。
	Tags []TagReq `json:"tags"`

	// **参数解释：** 操作标识（区分大小写）。 **约束限制：** 不涉及。 **取值范围：** - create：创建 - delete：删除  **默认取值：** 不涉及。
	Action string `json:"action"`
}

func (o BatchHandTags) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchHandTags struct{}"
	}

	return strings.Join([]string{"BatchHandTags", string(data)}, " ")
}
