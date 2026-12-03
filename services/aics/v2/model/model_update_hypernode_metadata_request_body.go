package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type UpdateHypernodeMetadataRequestBody struct {

	// **参数解释**: 元数据列表。 **约束限制**: 不允许传入重复key、黑名单中的key或以_sys_开头的key。更新后metadata总数不能超过80。 **取值范围**: 元数据数量为1-10。 **默认取值**: 不涉及。
	Metadata []Metadata `json:"metadata"`
}

func (o UpdateHypernodeMetadataRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateHypernodeMetadataRequestBody struct{}"
	}

	return strings.Join([]string{"UpdateHypernodeMetadataRequestBody", string(data)}, " ")
}
