package logger

import (
	"io"

	"github.com/sirupsen/logrus"
)

// errorSplitHook 将 Error+ 写入单独 writer
type errorSplitHook struct {
	writer    io.Writer
	formatter logrus.Formatter
}

func (h *errorSplitHook) Levels() []logrus.Level {
	return []logrus.Level{
		logrus.ErrorLevel,
		logrus.FatalLevel,
		logrus.PanicLevel,
	}
}

func (h *errorSplitHook) Fire(e *logrus.Entry) error {
	// 使用主 logger 的 formatter
	f := h.formatter
	if f == nil {
		f = &logrus.TextFormatter{}
	}
	b, err := f.Format(e)
	if err != nil {
		return err
	}
	_, _ = h.writer.Write(b)
	return nil
}
