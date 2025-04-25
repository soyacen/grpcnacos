# grpcnacos

`grpcnacos` 是一个基于 Nacos 的 gRPC 服务注册与发现库：一个 DSN 同时描述了 Nacos 服务端、要注册的服务实例和要订阅的服务名，注册器（Registrar）把实例写进 Nacos，解析器（Resolver）把服务名解析成健康实例的地址列表交给 gRPC 的 `round_robin` 之类的负载均衡策略。

## 特性

- 🚀 基于 Nacos 的服务注册与发现，一个 module、一个包
- 🔧 gRPC 服务注册器（`Registrar`）：注册 / 注销实例
- 🔍 gRPC 命名解析器（`Builder`）：注册 `nacos://` scheme，订阅 + 轮询兜底刷新地址列表
- ⚖️ 解析出的地址携带权重、集群与自定义元数据，可直接配合 gRPC 负载均衡
- 🛠️ 灵活的 DSN 配置方式，非法取值直接报错而不是被静默忽略
