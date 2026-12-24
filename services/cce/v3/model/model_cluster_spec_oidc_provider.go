package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ClusterSpecOidcProvider **参数解释：** 集群的OpenID Connect (OIDC) Provider配置信息。 **约束限制：** 该字段仅在获取指定的集群时返回。 **取值范围：** 不涉及 **默认取值：** 不涉及
type ClusterSpecOidcProvider struct {

	// **参数解释：** 是否开启集群的OIDC Provider功能。 **约束限制：** 不涉及 **取值范围：** - true: 已开启 - false: 未开启 **默认取值：** 不涉及
	OidcProviderEnabled *bool `json:"oidcProviderEnabled,omitempty"`

	// **参数解释：** OIDC Provider的访问地址。 **约束限制：** 不涉及 **取值范围：** 不涉及 **默认取值：** 不涉及
	OidcProviderUrl *string `json:"oidcProviderUrl,omitempty"`
}

func (o ClusterSpecOidcProvider) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ClusterSpecOidcProvider struct{}"
	}

	return strings.Join([]string{"ClusterSpecOidcProvider", string(data)}, " ")
}
