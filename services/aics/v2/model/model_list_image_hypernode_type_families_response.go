package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListImageHypernodeTypeFamiliesResponse Response Object
type ListImageHypernodeTypeFamiliesResponse struct {
	PageInfo *PageInfo `json:"page_info,omitempty"`

	// **参数解释**: 镜像支持的超节点规格族列表。该参数用于描述镜像可运行的超节点规格族名称，影响镜像的适用范围。 **约束限制**: 不涉及。 **取值范围**: 列表长度取决于实际关联的规格族数量。 **默认取值**: 不涉及，以实际关联的数量为准。
	HypernodeTypeFamilies *[]string `json:"hypernode_type_families,omitempty"`
	HttpStatusCode        int       `json:"-"`
}

func (o ListImageHypernodeTypeFamiliesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListImageHypernodeTypeFamiliesResponse struct{}"
	}

	return strings.Join([]string{"ListImageHypernodeTypeFamiliesResponse", string(data)}, " ")
}
