package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListUsersImpersonationBearerTokensRequest Request Object
type ListUsersImpersonationBearerTokensRequest struct {

	// **参数解释：** 状态 all 所有状态 active 活跃，未过期 inactive 非活跃，失效的。
	State *ListUsersImpersonationBearerTokensRequestState `json:"state,omitempty"`

	// **参数解释：** 检索内容
	Search *string `json:"search,omitempty"`

	// **参数解释：** 偏移量，从0开始。
	Offset *int32 `json:"offset,omitempty"`

	// **参数解释：** 返回数量。
	Limit *int32 `json:"limit,omitempty"`
}

func (o ListUsersImpersonationBearerTokensRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListUsersImpersonationBearerTokensRequest struct{}"
	}

	return strings.Join([]string{"ListUsersImpersonationBearerTokensRequest", string(data)}, " ")
}

type ListUsersImpersonationBearerTokensRequestState struct {
	value string
}

type ListUsersImpersonationBearerTokensRequestStateEnum struct {
	ALL      ListUsersImpersonationBearerTokensRequestState
	ACTIVE   ListUsersImpersonationBearerTokensRequestState
	INACTIVE ListUsersImpersonationBearerTokensRequestState
}

func GetListUsersImpersonationBearerTokensRequestStateEnum() ListUsersImpersonationBearerTokensRequestStateEnum {
	return ListUsersImpersonationBearerTokensRequestStateEnum{
		ALL: ListUsersImpersonationBearerTokensRequestState{
			value: "all",
		},
		ACTIVE: ListUsersImpersonationBearerTokensRequestState{
			value: "active",
		},
		INACTIVE: ListUsersImpersonationBearerTokensRequestState{
			value: "inactive",
		},
	}
}

func (c ListUsersImpersonationBearerTokensRequestState) Value() string {
	return c.value
}

func (c ListUsersImpersonationBearerTokensRequestState) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListUsersImpersonationBearerTokensRequestState) UnmarshalJSON(b []byte) error {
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
