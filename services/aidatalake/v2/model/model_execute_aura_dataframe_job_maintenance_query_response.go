package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ExecuteAuraDataframeJobMaintenanceQueryResponse Response Object
type ExecuteAuraDataframeJobMaintenanceQueryResponse struct {

	// **参数解释**：SQL执行结果（对齐ShowAuraV2SqlStatementResult），可见下方响应示例。 **取值范围**： ## StatementResponse - **status**（Integer）：请求整体执行状态。   - 0：成功。   - -1：失败。   - 1： 执行中。   - 2：执行完成但无结果集。   - 3：排队等待中。   - 4：语句未正常执行。 - **session_id**（String，UUID）：当前执行会话唯一标识。 - **statement_id**（String，UUID）：本次语句执行唯一标识。 - **results**（Array of StatementResult objects）：每条SQL执行结果。
	Body           *string `json:"body,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ExecuteAuraDataframeJobMaintenanceQueryResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ExecuteAuraDataframeJobMaintenanceQueryResponse struct{}"
	}

	return strings.Join([]string{"ExecuteAuraDataframeJobMaintenanceQueryResponse", string(data)}, " ")
}
