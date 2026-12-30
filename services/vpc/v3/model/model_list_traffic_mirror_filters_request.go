package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListTrafficMirrorFiltersRequest Request Object
type ListTrafficMirrorFiltersRequest struct {

	// 使用ID过滤查询或排序
	Id *[]string `json:"id,omitempty"`

	// 使用name过滤或排序
	Name *[]string `json:"name,omitempty"`

	// 使用description过滤查询
	Description *[]string `json:"description,omitempty"`

	// 功能说明：每页返回的个数 取值范围：0-2000
	Limit *int32 `json:"limit,omitempty"`

	// 分页查询起始的资源ID，为空时查询第一页
	Marker *string `json:"marker,omitempty"`

	// **参数解释**： 流量镜像筛选条件的镜像源类型，可以通过此字段过滤流量镜像筛选条件，支持传入多个类型过滤。 **约束限制**： 不涉及。 **取值范围**： - eni：弹性网卡  **默认取值**： 不涉及。
	Type *[]string `json:"type,omitempty"`
}

func (o ListTrafficMirrorFiltersRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListTrafficMirrorFiltersRequest struct{}"
	}

	return strings.Join([]string{"ListTrafficMirrorFiltersRequest", string(data)}, " ")
}
