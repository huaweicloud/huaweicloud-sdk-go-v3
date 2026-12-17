package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type SimpleTopNDimItem struct {

	// **参数解释**： 指标的维度名和维度值。 格式：维度名:维度值。
	Dim map[string]string `json:"dim,omitempty"`

	// **参数解释**： 查询的指标值 **取值范围**： 0到9999999999999.0
	Value float32 `json:"value,omitempty"`
}

func (o SimpleTopNDimItem) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SimpleTopNDimItem struct{}"
	}

	return strings.Join([]string{"SimpleTopNDimItem", string(data)}, " ")
}
