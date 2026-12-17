package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type CreateInstanceRequestBody struct {

	// ip类型：0-IPV4,1-IPV6。当resource_region为asia_pacific时，ip_type仅支持0-IPV4。
	IpType int32 `json:"ip_type"`

	// 资源区域：north_china-华北、east_china-华东、asia_pacific-亚太。
	ResourceRegion string `json:"resource_region"`

	// 保底带宽。当resource_region为north_china、east_china时，basic_bandwidth不可为空；当resource_region为asia_pacific时，basic_bandwidth必须为空。
	BasicBandwidth *int32 `json:"basic_bandwidth,omitempty"`

	// 弹性带宽。当resource_region为north_china、east_china时，elastic_bandwidth不可为空；当resource_region为asia_pacific时，elastic_bandwidth必须为空。
	ElasticBandwidth *int32 `json:"elastic_bandwidth,omitempty"`

	// 防护套餐：basic-保险防护，unlimited-无限防护。当resource_region为asia_pacific时，protection_package不可为空，当resource_region不为asia_pacific时，protection_package必须为空。
	ProtectionPackage *string `json:"protection_package,omitempty"`

	// 实例接入类型：0-网站类，1-IP接入。
	InstanceAccessType string `json:"instance_access_type"`

	// 防护域名数，步长为5。当instance_access_type为1-IP接入时，protected_domain必须为空，当instance_access_type为0-网站类时，protected_domain不可为空；当resource_region为north_china、east_china时，protected_domain取值范围[50,500]，当resource_region为asia_pacific时，protected_domain取值范围[10,200]。
	ProtectedDomain *int32 `json:"protected_domain,omitempty"`

	// 转发规则数，步长为5。当instance_access_type为1-IP接入时，forwarding_rule不可为空，当instance_access_type为0-网站类时，forwarding_rule必须为空；当resource_region为north_china、east_china时，forwarding_rule取值范围[50,500]，当resource_region为asia_pacific时，forwarding_rule取值范围[5,200]。
	ForwardingRule *int32 `json:"forwarding_rule,omitempty"`

	// 业务qps。当instance_access_type为1-IP接入时，basic_qps必须为空，当instance_access_type为0-网站类时，basic_qps不可为空；当resource_region为north_china、east_china时，basic_qps取值范围[3000,100000]，当resource_region为asia_pacific时，basic_qps取值范围[1000,100000]。
	BasicQps *int32 `json:"basic_qps,omitempty"`

	// 订购时长, 月：1,2,3,4,5,6,7,8,9个月，年：1年。
	Duration int32 `json:"duration"`

	// 购买数量。
	Amount int32 `json:"amount"`

	// 实例名称。一次创建多个实例时，系统会自动在实例名后增加后缀，例如：CAD-0001。
	InstanceName string `json:"instance_name"`

	// 业务带宽。
	ServiceBandwidth int32 `json:"service_bandwidth"`

	// 订购周期类型：2：月；3：年。
	PeriodType int32 `json:"period_type"`

	// 企业项目id。
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`

	// 弹性业务带宽类型, 置空表示不开启，2-日95，3-月95。当resource_region为north_china、east_china时，仅支持月95。
	ElasticServiceBandwidthType *int32 `json:"elastic_service_bandwidth_type,omitempty"`

	// 弹性业务带宽增加值
	ElasticServiceBandwidth *int32 `json:"elastic_service_bandwidth,omitempty"`
}

func (o CreateInstanceRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateInstanceRequestBody struct{}"
	}

	return strings.Join([]string{"CreateInstanceRequestBody", string(data)}, " ")
}
