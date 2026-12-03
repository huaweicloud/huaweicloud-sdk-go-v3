package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type UpdateNodeMetadataRequestBody struct {

	// **参数解释**: 节点元数据。 **约束限制**: 不允许传入重复key、系统保留key或以_sys_开头的key。 **取值范围**: 元数据数量为1-10。 **默认取值**: 不涉及。
	Metadata []Metadata `json:"metadata"`
}

func (o UpdateNodeMetadataRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateNodeMetadataRequestBody struct{}"
	}

	return strings.Join([]string{"UpdateNodeMetadataRequestBody", string(data)}, " ")
}
