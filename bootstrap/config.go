// Package bootstrap 提供两类装配组件：
//
//   - 契约段 → 组件的构造器：配置源（Nacos/Env/File/Etcd/Consul/Apollo/HTTP/
//     Kubernetes/Vault）、日志 Options、协议服务器 Provider；
//   - 契约无关的薄适配：把 bconf 契约字段映射为后端包的 Option，使后端包
//     保持零契约依赖。
//
// 装配编排不在这里：段的消费、阶段、依赖与停机序由 pkg/appkit 的声明式
// 引擎负责（Segment Provider 模型，见《Provider 接入》）。本包只回答
// 「给定契约的某一段，怎么造出对应的组件」。
//
// 设计原则：显式构造，不用 init() + blank import——调用方在代码里显式选择
// 组件，依赖图全程可见。
package bootstrap
