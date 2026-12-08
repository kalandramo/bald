# Encoding

统一的编解码抽象层：`encoding.Codec` 定义 Marshal/Unmarshal/Name 契约，各传输面
（HTTP / gRPC / WebSocket / SSE / Kafka / RabbitMQ / asynq）按**名称**取用编解码器
（如 `WithCodec("json")`），切换格式不改业务代码。

当前提供 3 种格式：`json`、`proto`、`yaml`。2026-11 精简下线了一批 reference-only
格式（`avro`/`bson`/`cbor`/`flatbuffers`/`gob`/`msgpack`/`thrift`/`toml`/`xml`），
清单与理由见[仓库 README §未接线能力](../README.md)——本文件不再列它们，避免文档
承诺代码没有的东西（判据 J8）。

## 核心设计

- **接口驱动**：编解码器实现 `Codec`（`Marshal` / `Unmarshal` / `Name`）
- **显式注册**：不用 `init()` + blank import 自注册——各格式包导出 `New()`，应用在
  装配期显式 `encoding.MustRegister(...)`；nil / 空名 / 重名一律 panic（fail-fast）
- **未注册即报错**：按名取用未注册的格式返回 `nil`，调用方 fail-fast，不静默回落
- **零依赖根包**：`encoding` 根包只有契约与注册表，不引三方库
- **大小写无关**：`"json"` / `"JSON"` / `"Json"` 等价
- **表可实例化**（ADR-0004 一期）：`encoding.NewRegistry()` 给出独立的一张表；
  包级 `MustRegister` / `GetCodec` / `Names` 是**默认表**的转发（签名与语义不变）。
  容器（App 作用域）未配置编码表时回退默认表——显式配置胜过全局默认，方向单一

## 布局

```
bald/encoding/          # 根包：Codec 契约 + 注册表（默认表 + 可实例化 Registry）
bald/encoding/json/     # 格式实现（聚合根的普通包，非独立 module）
bald/encoding/proto/
bald/encoding/yaml/
```

## Codec 接口

```go
type Codec interface {
    Marshal(v any) ([]byte, error)
    Unmarshal(data []byte, v any) error
    Name() string
}
```

## 快速开始

注册点在**装配期**（不是 `init()`——本包的原则就是不用 init 自注册）：

```go
import (
    "github.com/kalandramo/bald/encoding"
    jsoncodec "github.com/kalandramo/bald/encoding/json"
    protocodec "github.com/kalandramo/bald/encoding/proto"
    yamlcodec "github.com/kalandramo/bald/encoding/yaml"
)

// 例：bootstrap 的 codec 保证函数，被各面接线前调用。
func ensureCodecs() {
    if encoding.GetCodec("json") == nil {
        encoding.MustRegister(jsoncodec.New())
    }
    encoding.MustRegister(protocodec.New())
    encoding.MustRegister(yamlcodec.New())
}
```

注册后即可 `encoding.GetCodec("json")`；SSE / kafka / rabbitmq / asynq 的 `WithCodec`
取的就是这张表——**没注册就 fail-fast**（`broker/rabbitmq` 的报错文案与此同源）。

### 注册自定义编解码器

实现 `Codec` 三方法并 `MustRegister` 即可，名称唯一（重名 panic）：

```go
type csvCodec struct{}

func (csvCodec) Name() string { return "csv" }
```

## API 参考

| 函数 | 说明 |
|------|------|
| `MustRegister(c Codec)` | 显式注册；nil/空名/重名 panic（fail-fast），名称大小写无关 |
| `GetCodec(name string) Codec` | 按名称获取，未注册返回 `nil`（调用方 fail-fast） |
| `Names() []string` | 全部已注册名称（升序），用于诊断 |

## 格式清单

| 名称 | 包路径 | 依赖 | 说明 |
|------|--------|------|------|
| `json` | `encoding/json` | 标准库 | 通用缺省格式 |
| `proto` | `encoding/proto` | google.golang.org/protobuf | 参数须实现 `proto.Message`（protoc 生成体） |
| `yaml` | `encoding/yaml` | gopkg.in/yaml.v3 | 配置类载荷 |

`proto` 的约束只有一条：`Marshal` / `Unmarshal` 两侧都必须是 `proto.Message`，
普通结构体不被接受——这是 protobuf 运行时的形状要求，不是本包的额外限制。

## 设计原则

- **禁止手写编解码逻辑**：序列化一律经 `encoding.Codec`，不在业务里散 `json.Marshal`
- **按名切换**：传输层持有格式名而非具体类型，一行配置换格式
- **fail-fast 而非回落**：重复注册、未注册取用都在装配/启动期暴露
- **文档不超承诺**：格式清单只列存在的包；新增格式时同步本表与上面的清单
