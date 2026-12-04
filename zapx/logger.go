package zapx

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Options configures New.
type Options struct {
	Level zapcore.Level
}

// New returns a logger that writes JSON to stdout and redacts DefaultRedactKeys.
func New(o Options) *zap.Logger {
	return newLogger(o, zapcore.Lock(os.Stdout))
}

func newLogger(o Options, out zapcore.WriteSyncer) *zap.Logger {
	cfg := zap.NewProductionEncoderConfig()
	cfg.EncodeTime = zapcore.ISO8601TimeEncoder
	core := Redacting(zapcore.NewCore(zapcore.NewJSONEncoder(cfg), out, o.Level))
	return zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
}

// WithSink returns a logger that also writes every entry at or above minLevel to sink.
// Fields matching keys are redacted in what the sink receives. No keys means DefaultRedactKeys.
// Fields that logger got from With before this call do not reach the sink.
func WithSink(logger *zap.Logger, sink Sink, minLevel zapcore.LevelEnabler, keys ...string) *zap.Logger {
	sc := Redacting(SinkCore(sink, minLevel), keys...)
	return logger.WithOptions(zap.WrapCore(func(c zapcore.Core) zapcore.Core {
		return zapcore.NewTee(c, sc)
	}))
}
