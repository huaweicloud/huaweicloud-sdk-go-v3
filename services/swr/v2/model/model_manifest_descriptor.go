package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type ManifestDescriptor struct {

	// 被引用对象的MIME类型
	MediaType *string `json:"mediaType,omitempty"`

	// 被引用对象的大小，单位为字节
	Size *int64 `json:"size,omitempty"`

	// 被引用对象的摘要
	Digest *string `json:"digest,omitempty"`
}

func (o ManifestDescriptor) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ManifestDescriptor struct{}"
	}

	return strings.Join([]string{"ManifestDescriptor", string(data)}, " ")
}
