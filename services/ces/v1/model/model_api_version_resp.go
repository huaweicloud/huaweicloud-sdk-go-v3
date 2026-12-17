package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/sdktime"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ApiVersionResp **参数解释**： 描述 version 相关对象。 **取值范围**： 不涉及。
type ApiVersionResp struct {

	// **参数解释**： 版本ID（版本号），如V1.0。 **取值范围**： 长度为0到10的字符串。
	Id *string `json:"id,omitempty"`

	// **参数解释**： API的URL地址。
	Links *[]LinkResp `json:"links,omitempty"`

	// **参数解释**： 若该版本API 支持微版本，该参数表示支持的最大微版本号，如果不支持微版本，则为空。 **取值范围**： 不涉及
	Version *string `json:"version,omitempty"`

	// **参数解释**： 版本状态。 **取值范围**： - CURRENT：表示该版本为主推版本。 - SUPPORTED：表示为老版本，但是现在还继续支持。 - DEPRECATED：表示为废弃版本，存在后续删除的可能。
	Status *string `json:"status,omitempty"`

	// **参数解释**： 版本发布时间，采用UTC时间表示。如V1.0发布的时间2014-06-28T12:20:21Z。 **取值范围**： 不涉及。
	Updated *sdktime.SdkTime `json:"updated,omitempty"`

	// **参数解释**： 若该版本API 支持微版本，该参数表示支持的最小微版本号，如果不支持微版本，则为空。 **取值范围**： 不涉及。
	MinVersion *string `json:"min_version,omitempty"`
}

func (o ApiVersionResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ApiVersionResp struct{}"
	}

	return strings.Join([]string{"ApiVersionResp", string(data)}, " ")
}
