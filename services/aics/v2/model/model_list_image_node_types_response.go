package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListImageNodeTypesResponse Response Object
type ListImageNodeTypesResponse struct {
	PageInfo *PageInfo `json:"page_info,omitempty"`

	// **参数解释**: 镜像支持的节点规格ID列表。该参数用于描述镜像可运行的节点规格ID，影响镜像的适用范围。 **约束限制**: 不涉及。 **取值范围**: 列表长度取决于实际关联的节点规格数量。 **默认取值**: 不涉及，以实际关联的数量为准。
	NodeTypeIds    *[]string `json:"node_type_ids,omitempty"`
	HttpStatusCode int       `json:"-"`
}

func (o ListImageNodeTypesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListImageNodeTypesResponse struct{}"
	}

	return strings.Join([]string{"ListImageNodeTypesResponse", string(data)}, " ")
}
