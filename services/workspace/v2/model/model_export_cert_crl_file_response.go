package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"io"

	"strings"
)

// ExportCertCrlFileResponse Response Object
type ExportCertCrlFileResponse struct {
	HttpStatusCode int           `json:"-"`
	Body           io.ReadCloser `json:"-" type:"stream"`
}

func (o ExportCertCrlFileResponse) Consume(writer io.Writer) (int64, error) {
	written, err := io.Copy(writer, o.Body)
	defer o.Body.Close()

	return written, err
}

func (o ExportCertCrlFileResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ExportCertCrlFileResponse struct{}"
	}

	return strings.Join([]string{"ExportCertCrlFileResponse", string(data)}, " ")
}
