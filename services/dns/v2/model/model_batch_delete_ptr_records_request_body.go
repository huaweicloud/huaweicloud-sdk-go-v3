package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeletePtrRecordsRequestBody **参数解释：** 批量删除反向解析记录请求，包含待删除的弹性公网IP ID列表。 **约束限制：** 不涉及。
type BatchDeletePtrRecordsRequestBody struct {

	// **参数解释：** 待删除反向解析记录ID列表。该字段为字符串数组，每个元素为一个弹性公网IP对应的反向解析记录ID。获取方式：通过查询反向解析列表（ListPtrRecords）接口获取。 **约束限制：** 最多支持50个。
	FloatingipIds *[]string `json:"floatingip_ids,omitempty"`
}

func (o BatchDeletePtrRecordsRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeletePtrRecordsRequestBody struct{}"
	}

	return strings.Join([]string{"BatchDeletePtrRecordsRequestBody", string(data)}, " ")
}
