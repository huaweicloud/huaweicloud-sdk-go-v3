package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// L7Rule L7转发规则
type L7Rule struct {

	// **参数解释**： 转发规则的管理状态。该字段无效，返回值固定为true。  **取值范围**： 固定为true。  不支持该字段，请勿使用。
	AdminStateUp bool `json:"admin_state_up"`

	// **参数解释**： 转发规则的匹配方式。  **取值范围**： - type 为 HOST_NAME：EQUAL_TO（精确匹配）；开启高级转发策略且支持扩展通配符时还支持 REGEX（正则匹配）。 - type 为 PATH：REGEX（正则匹配）、STARTS_WITH（前缀匹配）、EQUAL_TO（精确匹配）。 - type 为 METHOD、SOURCE_IP、HEADER、QUERY_STRING、COOKIE、RESPONSE_HEADER、RESPONSE_STATUS_CODE：仅支持 EQUAL_TO（精确匹配）。
	CompareType string `json:"compare_type"`

	// **参数解释**： 匹配内容的键，即匹配项的名称。  **取值范围**： 不涉及  [不支持该字段，请勿使用。](tag:hcso_dt)
	Key string `json:"key"`

	// **参数解释**： 转发规则所在的项目ID。  **取值范围**： 不涉及
	ProjectId string `json:"project_id"`

	// **参数解释**： 转发规则类别。  **取值范围**： - HOST_NAME：匹配域名。 - PATH：匹配请求路径。 - METHOD：匹配请求方法。 - HEADER：匹配请求头。 - QUERY_STRING：匹配请求查询参数。 - SOURCE_IP：匹配请求源IP地址。 - COOKIE：匹配Cookie信息。
	Type L7RuleType `json:"type"`

	// **参数解释**： 匹配内容的值。  **取值范围**： - 当type为HOST_NAME时，字符串只能包含英文字母、数字、-、.、*，必须以字母、数字或*开头。若域名中包含*，则*只能出现在开头且必须以*.开始。 - 当type为PATH时，当转发规则的compare_type为STARTS_WITH、EQUAL_TO时，字符串只能包含英文字母、数字、_~';@^-%#&$.*+?,=!:|\\/()\\[\\]{}，且必须以/开头。 - 当type为METHOD、SOURCE_IP、HEADER、QUERY_STRING时，该字段无意义，使用conditions来指定key、value。
	Value string `json:"value"`

	// **参数解释**： provisioning状态，即转发规则的配置状态。该字段已无效，返回值固定为ACTIVE。  **取值范围**： 固定为ACTIVE。
	ProvisioningStatus string `json:"provisioning_status"`

	// **参数解释**： 是否反向匹配。true表示反向匹配，false表示正向匹配。  **取值范围**： 不涉及
	Invert bool `json:"invert"`

	// **参数解释**： 规则ID。  **取值范围**： 不涉及
	Id string `json:"id"`

	// **参数解释**： 转发规则的匹配条件。  **取值范围**： 不涉及  [不支持该字段，请勿使用。](tag:hcso_dt)  [荷兰region不支持该字段，请勿使用。](tag:dt)
	Conditions []RuleCondition `json:"conditions"`

	// **参数解释**： 创建时间。  **取值范围**： 格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。  [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。 ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
	CreatedAt *string `json:"created_at,omitempty"`

	// **参数解释**： 更新时间。  **取值范围**： 格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。  [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。 ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
	UpdatedAt *string `json:"updated_at,omitempty"`
}

func (o L7Rule) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "L7Rule struct{}"
	}

	return strings.Join([]string{"L7Rule", string(data)}, " ")
}

type L7RuleType struct {
	value string
}

type L7RuleTypeEnum struct {
	HOST_NAME    L7RuleType
	PATH         L7RuleType
	METHOD       L7RuleType
	HEADER       L7RuleType
	QUERY_STRING L7RuleType
	SOURCE_IP    L7RuleType
}

func GetL7RuleTypeEnum() L7RuleTypeEnum {
	return L7RuleTypeEnum{
		HOST_NAME: L7RuleType{
			value: "HOST_NAME",
		},
		PATH: L7RuleType{
			value: "PATH",
		},
		METHOD: L7RuleType{
			value: "METHOD",
		},
		HEADER: L7RuleType{
			value: "HEADER",
		},
		QUERY_STRING: L7RuleType{
			value: "QUERY_STRING",
		},
		SOURCE_IP: L7RuleType{
			value: "SOURCE_IP",
		},
	}
}

func (c L7RuleType) Value() string {
	return c.value
}

func (c L7RuleType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *L7RuleType) UnmarshalJSON(b []byte) error {
	myConverter := converter.StringConverterFactory("string")
	if myConverter == nil {
		return errors.New("unsupported StringConverter type: string")
	}

	interf, err := myConverter.CovertStringToInterface(strings.Trim(string(b[:]), "\""))
	if err != nil {
		return err
	}

	if val, ok := interf.(string); ok {
		c.value = val
		return nil
	} else {
		return errors.New("convert enum data to string error")
	}
}
