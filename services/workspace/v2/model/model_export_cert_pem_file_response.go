package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"io"

	"strings"
)

// ExportCertPemFileResponse Response Object
type ExportCertPemFileResponse struct {
	HttpStatusCode int           `json:"-"`
	Body           io.ReadCloser `json:"-" type:"stream"`
}

func (o ExportCertPemFileResponse) Consume(writer io.Writer) (int64, error) {
	written, err := io.Copy(writer, o.Body)
	defer o.Body.Close()

	return written, err
}

func (o ExportCertPemFileResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ExportCertPemFileResponse struct{}"
	}

	return strings.Join([]string{"ExportCertPemFileResponse", string(data)}, " ")
}
