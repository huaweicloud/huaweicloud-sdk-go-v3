package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchAddAccountsRequest Request Object
type BatchAddAccountsRequest struct {

	// **参数解释**: 如果正在使用临时安全凭据，则此 header 是必需的，该值是临时安全凭据的安全令牌（会话令牌）。通过IAM服务的获取临时访问密钥接口获取临时安全凭据。 **约束限制**: 不涉及 **取值范围**: 不涉及字符类型限制。 最小长度0、最大长度32768。 **默认取值**: 不涉及
	XSecurityToken *string `json:"X-Security-Token,omitempty"`

	// Region ID
	Region *string `json:"region,omitempty"`

	// 主机所属的企业项目ID。 开通企业项目功能后才需要配置企业项目。 企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`

	Body *BatchAddAccountsRequestInfo `json:"body,omitempty"`
}

func (o BatchAddAccountsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchAddAccountsRequest struct{}"
	}

	return strings.Join([]string{"BatchAddAccountsRequest", string(data)}, " ")
}
