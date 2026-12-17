package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateEipRecordSetRequest Request Object
type CreateEipRecordSetRequest struct {

	// **参数解释：** 租户的区域信息。 获取方式：通过查询区域列表接口或参见地区和终端节点获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Region string `json:"region"`

	// **参数解释：** 弹性公网IP（EIP）的ID。 获取方式：通过查询弹性公网IP列表接口获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	FloatingipId string `json:"floatingip_id"`

	Body *CreatePtrReq `json:"body,omitempty"`
}

func (o CreateEipRecordSetRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateEipRecordSetRequest struct{}"
	}

	return strings.Join([]string{"CreateEipRecordSetRequest", string(data)}, " ")
}
