package appkit

// stdface_stubs_test.go —— 引擎测试取内置 server 面的入口。
//
// 真实实现住在 pkg/appkit/backends（组合层，SEG9-A4：引擎不 import 协议适配器
// contract 工厂）。backends 不依赖引擎，测试直接引用其构造器——这里只留一层
// 命名薄壳，让用例读起来仍是「装配内置两面」。

import (
	"github.com/kalandramo/bald/pkg/appkit/api"
	"github.com/kalandramo/bald/pkg/appkit/backends"
)

func stubStandardHTTPProvider() api.Provider { return backends.StandardHTTPProvider() }
func stubStandardGRPCProvider() api.Provider { return backends.StandardGRPCProvider() }
