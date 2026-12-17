package log_context

import "slices"

type LogValues struct {
	kvs []any
}

func (v *LogValues) valueIndex(key string) int {
	kvs := v.All()
	for i := 0; i+1 < len(kvs); i += 2 {
		if kvs[i] == key {
			return i + 1
		}
	}
	return -1
}

func (v *LogValues) Set(key string, value any) {
	if i := v.valueIndex(key); i >= 0 {
		v.kvs[i] = value
		return
	}
	if len(v.kvs) < ArrayLimit {
		v.kvs = append(v.kvs, key, value)
	}
}

func (v *LogValues) Get(key string) (value any, ok bool) {
	if i := v.valueIndex(key); i >= 0 {
		return v.kvs[i], true
	}
	return nil, false
}

func (v *LogValues) All() []any {
	if v == nil {
		return []any{}
	}
	return v.kvs
}

func (v *LogValues) GetStr(key string) (value string, ok bool) {
	val, ok := v.Get(key)
	if !ok {
		return "", ok
	}
	value, ok = val.(string)
	return value, ok
}

func (v *LogValues) Copy() *LogValues {
	return &LogValues{kvs: slices.Clone(v.All())}
}
