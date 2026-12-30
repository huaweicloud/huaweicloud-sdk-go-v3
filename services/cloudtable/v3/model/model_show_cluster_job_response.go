package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ShowClusterJobResponse Response Object
type ShowClusterJobResponse struct {

	// **参数解释**：任务ID，与请求路径中的job_id一致。 **取值范围**：只能由英文字母、数字组成，且长度为1-64个字符。
	JobId *string `json:"job_id,omitempty"`

	// **参数解释**：任务的执行状态。 **取值范围**： - PENDING：已受理但尚未开始执行 - RUNNING：执行中 - SUCCEEDED：执行成功 - FAILED：执行失败
	Status *ShowClusterJobResponseStatus `json:"status,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ShowClusterJobResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowClusterJobResponse struct{}"
	}

	return strings.Join([]string{"ShowClusterJobResponse", string(data)}, " ")
}

type ShowClusterJobResponseStatus struct {
	value string
}

type ShowClusterJobResponseStatusEnum struct {
	PENDING   ShowClusterJobResponseStatus
	RUNNING   ShowClusterJobResponseStatus
	SUCCEEDED ShowClusterJobResponseStatus
	FAILED    ShowClusterJobResponseStatus
}

func GetShowClusterJobResponseStatusEnum() ShowClusterJobResponseStatusEnum {
	return ShowClusterJobResponseStatusEnum{
		PENDING: ShowClusterJobResponseStatus{
			value: "PENDING",
		},
		RUNNING: ShowClusterJobResponseStatus{
			value: "RUNNING",
		},
		SUCCEEDED: ShowClusterJobResponseStatus{
			value: "SUCCEEDED",
		},
		FAILED: ShowClusterJobResponseStatus{
			value: "FAILED",
		},
	}
}

func (c ShowClusterJobResponseStatus) Value() string {
	return c.value
}

func (c ShowClusterJobResponseStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowClusterJobResponseStatus) UnmarshalJSON(b []byte) error {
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
