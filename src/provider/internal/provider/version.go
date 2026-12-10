package provider

// 版本信息，编译时可通过 ldflags 注入：
//
//	go build -ldflags="-X github.com/quanttide/qtcloud-data-provider/internal/provider.Version=v0.1.1-alpha.1"
var Version = "v0.1.1-alpha.1"
