package fairqueue

// Options 用于创建 FairQueue 的配置项
type Options struct {
	// Strategy 表示调度策略，目前支持 "drr"
	Strategy string
}

// DefaultOptions 返回默认配置
func DefaultOptions() Options {
	return Options{Strategy: "drr"}
}
