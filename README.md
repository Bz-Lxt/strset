# strset

进程内字符串集合：去重保存，按字典序导出副本。

```go
s := strset.New()
_ = s.Add("b")
_ = s.Add("a")
ms := s.Members()
```

演示：`go run ./cmd/strset b a b`。
