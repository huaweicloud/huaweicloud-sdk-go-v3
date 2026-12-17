package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdatePtrRequest Request Object
type UpdatePtrRequest struct {

	// **参数解释：** 反向解析ID。 获取方式：通过查询反向解析列表（ListPtrRecords）接口获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	PtrId string `json:"ptr_id"`

	Body *UpdatePtrRequestBody `json:"body,omitempty"`
}

func (o UpdatePtrRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdatePtrRequest struct{}"
	}

	return strings.Join([]string{"UpdatePtrRequest", string(data)}, " ")
}
