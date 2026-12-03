package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListImagesResponse Response Object
type ListImagesResponse struct {
	PageInfo *PageInfo `json:"page_info,omitempty"`

	// **参数解释** : 镜像列表 **取值范围** : 不涉及。
	Images         *[]Image `json:"images,omitempty"`
	HttpStatusCode int      `json:"-"`
}

func (o ListImagesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListImagesResponse struct{}"
	}

	return strings.Join([]string{"ListImagesResponse", string(data)}, " ")
}
