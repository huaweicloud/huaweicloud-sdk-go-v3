package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListTagResponse Response Object
type ListTagResponse struct {

	// **参数解释：** 标签资源信息列表。 该字段为数组，每个元素包含资源ID、资源详情及标签等。
	Resources *[]ResourceItem `json:"resources,omitempty"`

	// **参数解释：** 资源总数。 **取值范围：** 不涉及。
	TotalCount     *int32 `json:"total_count,omitempty"`
	HttpStatusCode int    `json:"-"`
}

func (o ListTagResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListTagResponse struct{}"
	}

	return strings.Join([]string{"ListTagResponse", string(data)}, " ")
}
