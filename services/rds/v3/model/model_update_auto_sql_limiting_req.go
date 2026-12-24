package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateAutoSqlLimitingReq 设置自治限流请求体。
type UpdateAutoSqlLimitingReq struct {

	// **参数解释**：  CPU使用率阈值。  **约束限制**：  condition参数为空时，cpu_usage与active_sessions参数只能填入一个。  **取值范围**：  70-100。  **默认取值**：  不涉及。
	CpuUsage *int32 `json:"cpu_usage,omitempty"`

	// **参数解释**：  活跃会话数阈值。  **约束限制**：  condition参数为空时，cpu_usage与active_sessions参数只能填入一个。  **取值范围**：  1-5000。  **默认取值**：  不涉及。
	ActiveSessions *int32 `json:"active_sessions,omitempty"`

	// **参数解释**：  进行CPU、活跃会话的复合判断条件。  **约束限制**：  不涉及。  **取值范围**：  - or：cpu_usage和active_sessions条件满足任意一种，进行自治限流。 - and：cpu_usage和active_sessions条件均满足时，进行自治限流。 - 空：只使用cpu_usage和active_sessions中的一种条件进行限流检测。  **默认取值**：  空。
	Condition *string `json:"condition,omitempty"`

	// **参数解释**：  触发限流的异常事件持续时长（分钟）。  **约束限制**：  不涉及。  **取值范围**：  2-60。  **默认取值**：  不涉及。
	Duration int32 `json:"duration"`

	// **参数解释**：  限流时间窗起始时间。  **约束限制**：  不涉及。  **取值范围**：  00:00-23:59。  **默认取值**：  不涉及。
	StartTime string `json:"start_time"`

	// **参数解释**：  限流时间窗结束时间。  **约束限制**：  不涉及。  **取值范围**：  00:00-23:59。  **默认取值**：  不涉及。
	EndTime string `json:"end_time"`

	// **参数解释**：  限流期间，允许执行的SQL数量。  **约束限制**：  仅当is_keyword不为true时，该参数生效。  **取值范围**：  0-5000。  **默认取值**：  不涉及。
	SessionAllow int32 `json:"session_allow"`

	// **参数解释**：  限流的用户列表。  **约束限制**：  仅当is_keyword不为true时，该参数生效。  **取值范围**：  不涉及。  **默认取值**：  不涉及。
	User *[]string `json:"user,omitempty"`

	// **参数解释**：  限流的数据库库名列表。  **约束限制**：  仅当is_keyword不为true时，该参数生效。  **取值范围**：  不涉及。  **默认取值**：  不涉及。
	Db *[]string `json:"db,omitempty"`

	// **参数解释**：  每次限流的最大时长（分钟）。  **约束限制**：  不涉及。  **取值范围**：  1-1440。  **默认取值**：  不涉及。
	ClearTime int32 `json:"clear_time"`

	// **参数解释**：  自治限流是否使用关键字限流。  **约束限制**：  该功能为白名单功能，如果需要使用，请提交工单申请。  **取值范围**：  - true：自治限流使用关键字限流。 - false：自治限流使用非关键字限流。  **默认取值**：  false。
	IsKeyword *bool `json:"is_keyword,omitempty"`

	// **参数解释**：  触发自治限流关键字限流时，单条限流规则限制的SQL并发数。  **约束限制**：  仅当is_keyword为true时，该参数生效。  **取值范围**：  0-10000000。  **默认取值**：  不涉及。
	MaxConcurrency *int32 `json:"max_concurrency,omitempty"`

	// **参数解释**：  是否保留已有SQL限流规则。  使用关键字方式限流会开启SQL限流开关，如果当前SQL限流开关状态为关闭，SQL限流规则将被清理。  **约束限制**：  仅当is_keyword为true时，该参数生效。  **取值范围**：  - true：保留存量限流规则。 - false：不保留存量限流规则。  **默认取值**：  false。
	RetainSqlRule *bool `json:"retain_sql_rule,omitempty"`

	// **参数解释**：  使用关键字自治限流，触发限流时是否kill满足规则的已有会话。  **约束限制**：  仅当is_keyword为true时，该参数生效。  **取值范围**：  - true：触发限流时kill满足规则的已有会话。 - false：触发限流时不kill满足规则的已有会话。  **默认取值**：  false。
	KillSessionSwitch *bool `json:"kill_session_switch,omitempty"`
}

func (o UpdateAutoSqlLimitingReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateAutoSqlLimitingReq struct{}"
	}

	return strings.Join([]string{"UpdateAutoSqlLimitingReq", string(data)}, " ")
}
