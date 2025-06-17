# grpcnacos

`grpcnacos` 是一个基于 Nacos 的 gRPC 服务注册与发现库：一个 DSN 同时描述了 Nacos 服务端、要注册的服务实例和要订阅的服务名，注册器（Registrar）把实例写进 Nacos，解析器（Resolver）把服务名解析成健康实例的地址列表交给 gRPC 的 `round_robin` 之类的负载均衡策略。

## 特性

- 🚀 基于 Nacos 的服务注册与发现，一个 module、一个包
- 🔧 gRPC 服务注册器（`Registrar`）：注册 / 注销实例
- 🔍 gRPC 命名解析器（`Builder`）：注册 `nacos://` scheme，订阅 + 轮询兜底刷新地址列表
- ⚖️ 解析出的地址携带权重、集群与自定义元数据，可直接配合 gRPC 负载均衡
- 🛠️ 灵活的 DSN 配置方式，非法取值直接报错而不是被静默忽略

## 安装

```bash
go get github.com/soyacen/grpcnacos
```

## 快速开始

### 服务注册器

```go
package main

import (
    "context"
    "log"

    "github.com/soyacen/grpcnacos"
)

func main() {
    // ip / port 是注册器必填参数：它们描述「本进程对外暴露的地址」
    registrar, err := grpcnacos.NewRegistrar(
        "nacos://localhost:8848/my-service?group=DEFAULT_GROUP&ip=127.0.0.1&port=9101")
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()
    if err := registrar.Register(ctx); err != nil {
        log.Fatal(err)
    }

    // 服务运行...

    if err := registrar.Deregister(ctx); err != nil {
        log.Fatal(err)
    }
}
```

### 命名解析器

```go
package main

import (
    "log"
    "time"

    _ "github.com/soyacen/grpcnacos" // 导入即注册 nacos:// scheme
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
    pb "your-service-package" // 替换为你的 protobuf 生成包
)

func main() {
    // 直接使用连接串：一次调用发出
    conn, err := grpc.NewClient(
        "nacos://localhost:8848/my-service?group=DEFAULT_GROUP&namespace=public",
        grpc.WithTransportCredentials(insecure.NewCredentials()),
        grpc.WithDefaultServiceConfig(`{"loadBalancingPolicy":"round_robin"}`))
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()

    client := pb.NewYourServiceClient(conn)

    ctx, cancel := context.WithTimeout(context.Background(), time.Second)
    defer cancel()

    resp, err := client.YourMethod(ctx, &pb.YourRequest{})
    if err != nil {
        log.Fatal(err)
    }
    log.Printf("Response: %v", resp)
}
```

只看 DSN 时用 `grpcnacos.ParseDsn`：

```go
parsed, err := grpcnacos.ParseDsn(ctx, "resolver", "nacos://localhost:8848/my-service?group=DEFAULT_GROUP")
if err != nil {
    log.Fatal(err)
}
// parsed.ClientParam  / parsed.SubscribeParam
```

可运行示例见 [example/server](example/server) 与 [example/client](example/client)，端到端脚本见 `scripts/example-e2e.sh`。
