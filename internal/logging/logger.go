package logging

import (
	"go.uber.org/zap"
)

// Logger：对 zap.Logger 的轻封装（便于统一 WithFields / 未来替换实现）
type Logger struct {
	z *zap.Logger
}

func New(lg *zap.Logger) *Logger {
	if lg == nil {
		lg = zap.NewNop()
	}
	return &Logger{z: lg}
}

func (l *Logger) Zap() *zap.Logger {
	if l == nil || l.z == nil {
		return zap.NewNop()
	}
	return l.z
}

func (l *Logger) With(fields ...zap.Field) *Logger {
	return &Logger{z: l.Zap().With(fields...)}
}

func (l *Logger) Info(msg string, fields ...zap.Field)  { l.Zap().Info(msg, fields...) }
func (l *Logger) Warn(msg string, fields ...zap.Field)  { l.Zap().Warn(msg, fields...) }
func (l *Logger) Error(msg string, fields ...zap.Field) { l.Zap().Error(msg, fields...) }
