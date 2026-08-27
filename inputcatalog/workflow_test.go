package inputcatalog_test

import (
    "testing"
    "ruleengine/inputdecoder"
    "ruleengine/inputcatalog"
)

func Test025InputcatalogLifecycle(t *testing.T) {
    decoder := inputdecoder.NewDecoder()
    cache := inputcatalog.NewCache()
    first := decoder.Decode("case-025-first")
    _ = decoder.Decode("case-025-later")
    cache.Put("case-025", first)
    got := cache.Get("case-025")
    if string(got) != "case-025-first" { t.Errorf("求值输入缓存应保留首批内容 %q，实际 %q", "case-025-first", string(got)) }
    if len(got) > 0 { got[0] = 'X' }
    again := cache.Get("case-025")
    if string(again) != "case-025-first" { t.Errorf("求值输入缓存读取方修改后缓存被污染为 %q", string(again)) }
}
