package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type Extension struct {

	// **参数解释**： EP ID，即企业后端服务（Enterprise Backend）的ID。当service_lb_mode为ep模式（LB支持跨租户访问）时，该ID用于标识LB绑定的企业后端服务实例。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	EpId *string `json:"ep_id,omitempty"`

	// **参数解释**： EP Service ID，即企业后端服务（Enterprise Backend）的实例服务ID，用于标识ep模式下LB绑定的企业后端服务实例，与ep_id共同确定LB跨租户访问的后端服务。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	EpServiceId *string `json:"ep_service_id,omitempty"`
}

func (o Extension) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Extension struct{}"
	}

	return strings.Join([]string{"Extension", string(data)}, " ")
}
