package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateAt **参数解释**: 资源或操作的创建时间。 **取值范围**: 格式为yyyy-MM-dd'T'HH:mm:ss.SSSXXX。例如：2026-05-22T06:30:45.123Z。
type CreateAt struct {
}

func (o CreateAt) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateAt struct{}"
	}

	return strings.Join([]string{"CreateAt", string(data)}, " ")
}
