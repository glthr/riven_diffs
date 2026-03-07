package progressbar

import (
	"io"
	"os"
)

var outputWriter io.Writer = os.Stdout

func SetOutput(writer io.Writer) {
	if writer != nil {
		outputWriter = writer
	}
}
