package log_context

import (
	"context"

	"github.com/google/uuid"
)

type ctxKey string

const LogContextKeyStr = ctxKey("LCK")
const UnnamedKeyStr = "unnamed"
const GinCtxRequestIdKeyStr = "x-req-id"
const GinCtxTraceIdKeyStr = "x-tra-id"
const CtxRequestId = "reqId"
const CtxTraceId = "traId"
const ArrayLimit = 100

// CopyLogContext returns a child of ctx with its own copy of the log fields.
func CopyLogContext(ctx context.Context) context.Context {
	return CopyLogContextTo(ctx, ctx)
}

// CopyLogContextTo returns a child of dst with its log fields replaced by a
// shallow copy of src's fields. Other values, deadlines and cancellation follow dst.
// A nil dst uses context.Background. A nil src supplies no fields.
func CopyLogContextTo(dst, src context.Context) context.Context {
	if dst == nil {
		dst = context.Background()
	}
	return context.WithValue(dst, LogContextKeyStr, getContextLogValues(src).Copy())
}

func GetLogContext(ctx context.Context) []any {
	return getContextLogValues(ctx).All()
}

func SetLogContextKeyValue(ctx context.Context, key string, value any) context.Context {
	lv := getContextLogValues(ctx)
	if lv == nil {
		lv = &LogValues{}
		val := ctx.Value(LogContextKeyStr)
		if val != nil {
			lv.Set(UnnamedKeyStr, val)
		}
		lv.Set(key, value)
		ctx = context.WithValue(ctx, LogContextKeyStr, lv)
		return ctx
	}
	lv.Set(key, value)
	return ctx
}

func SetLogContextKeyStringValueIfNotEmpty(ctx context.Context, key string, value string) context.Context {
	if value != "" {
		return SetLogContextKeyValue(ctx, key, value)
	}
	return ctx
}

func GetLogContextValue(ctx context.Context, key string) (value any, ok bool) {
	lv := getContextLogValues(ctx)
	return lv.Get(key)
}

func GetLogContextValueAsString(ctx context.Context, key string) (value string, ok bool) {
	lv := getContextLogValues(ctx)
	return lv.GetStr(key)
}

func getContextLogValues(ctx context.Context) *LogValues {
	if ctx == nil {
		return nil
	}
	lv, _ := ctx.Value(LogContextKeyStr).(*LogValues)
	return lv
}

func NewTrackLogContext(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	ctx = SetLogContextKeyValue(ctx, CtxRequestId, NewId())
	ctx = SetLogContextKeyValue(ctx, CtxTraceId, NewId())
	return ctx
}

func SetTrackLogContext(ctx context.Context, reqId string, traId string) context.Context {
	if reqId == "" {
		reqId = NewId()
	}
	if traId == "" {
		traId = NewId()
	}
	ctx = SetLogContextKeyValue(ctx, CtxRequestId, reqId)
	ctx = SetLogContextKeyValue(ctx, CtxTraceId, traId)
	return ctx
}

func GetLogTrackContext(ctx context.Context) (reqId string, traId string) {
	reqId, _ = GetLogContextValueAsString(ctx, CtxRequestId)
	traId, _ = GetLogContextValueAsString(ctx, CtxTraceId)
	if reqId == "" {
		reqId = NewId()
	}
	if traId == "" {
		traId = NewId()
	}
	return
}

func NewId() string {
	return uuid.New().String()[:13]
}
