package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/sdktime"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowHyperGroupResponse Response Object
type ShowHyperGroupResponse struct {

	// **参数解释**: 超节点组唯一标识UUID。 **取值范围**: UUID格式。
	Id *string `json:"id,omitempty"`

	// **参数解释**: 超节点组名称。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	Name *string `json:"name,omitempty"`

	// **参数解释**: 超节点组所属的集群ID。 **取值范围**: UUID格式。
	ClusterId *string `json:"cluster_id,omitempty"`

	// **参数解释**: 资源或操作的创建时间。 **取值范围**: 格式为yyyy-MM-dd'T'HH:mm:ss.SSSXXX。例如：2026-05-22T06:30:45.123Z。
	CreatedAt      *sdktime.SdkTime `json:"created_at,omitempty"`
	HttpStatusCode int              `json:"-"`
}

func (o ShowHyperGroupResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowHyperGroupResponse struct{}"
	}

	return strings.Join([]string{"ShowHyperGroupResponse", string(data)}, " ")
}
