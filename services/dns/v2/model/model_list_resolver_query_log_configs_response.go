package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListResolverQueryLogConfigsResponse Response Object
type ListResolverQueryLogConfigsResponse struct {

	// **参数解释：** 解析器访问日志列表。 该字段为数组，每个元素包含日志配置ID、LTS日志组ID及日志主题ID等。
	ResolverQueryLogConfigs *[]ResolverQueryLogConfig `json:"resolver_query_log_configs,omitempty"`

	PageInfo       *PageInfo `json:"page_info,omitempty"`
	HttpStatusCode int       `json:"-"`
}

func (o ListResolverQueryLogConfigsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListResolverQueryLogConfigsResponse struct{}"
	}

	return strings.Join([]string{"ListResolverQueryLogConfigsResponse", string(data)}, " ")
}
