package rulecatalog_test

import (
    "testing"
    "ruleengine/ruledecoder"
    "ruleengine/rulecatalog"
)

func Test021RulecatalogLifecycle(t *testing.T) {
    decoder := ruledecoder.NewDecoder()
    cache := rulecatalog.NewCache()
    first := decoder.Decode("case-021-first")
    _ = decoder.Decode("case-021-later")
    cache.Put("case-021", first)
    got := cache.Get("case-021")
    if string(got) != "case-021-first" { t.Errorf("规则标签缓存应保留首批内容 %q，实际 %q", "case-021-first", string(got)) }
    if len(got) > 0 { got[0] = 'X' }
    again := cache.Get("case-021")
    if string(again) != "case-021-first" { t.Errorf("规则标签缓存读取方修改后缓存被污染为 %q", string(again)) }
}
