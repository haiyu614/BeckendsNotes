### Consul

#### 用途
- 注册中心
- 配置中心
- 服务发现

#### 组成
- Consul server
- Consul client
- Consul connect

#### 服务注册和发现的整体链路
- 首先服务启动时，先定义好自己的服务名、端口，健康检查等注册信息，发送给Consul Client
- Consul client部署在和服务同一个主机上，默认在localhost:8300
- 如果有设置sidecar代理，则直接由sidecar承包剩余工作
- 没有配置sidecar，则由Consul client向Consul server发送服务注册信息
- Consul server接收到服务注册信息后，通过Raft协议将信息同步给其他Consul server，然后查询到所有可用的服务节点，返回给Consul client
- Consul client通过轮询等负载均衡算法选择一个节点交给服务调用


#### Consul connect + Envoy（sidecar）服务间通信
- Consul connect作为指挥者，设置了包括鉴权规则，mTLS加密等安全策略
- sidecar是Consul connect的执行者，Envoy服务网格还有流量控制，负载均衡等功能
- sidecar包在节点外的中间层，服务间通信都会经过