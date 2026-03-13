# k8s-scratch — 从零实现的类 Kubernetes 编排系统

用 Go 实现的简化版容器编排系统，包含**控制平面**（API Server、Scheduler、Controller Manager、State Store）和**节点侧**（Node Agent + Docker 运行时），用于学习 K8s 的核心思想：**期望状态 + 调和循环**。

## 架构概览

```
                    +-------------------+
                    |    API Server     |  :8080
                    +---------+---------+
                              |
          +-------------------+-------------------+
          |                                       |
  +-------v-------+                   +----------v----------+
  |   Scheduler    |                   | Replica Controller  |
  +-------+--------+                   +----------+----------+
          |                                       |
          +-------------------+-------------------+
                              |
                      +-------v-------+
                      |  State Store   |  (内存键值)
                      +-------+--------+
                              |
                      +-------v--------+
                      |   Node Agent   |  + Docker CLI
                      |  (单节点演示)   |
                      +----------------+
```

## 核心对象

| 对象 | 说明 |
|------|------|
| **Pod** | 最小调度单元，对应一个容器（name, image, node, status） |
| **Node** | 工作节点，带资源容量与状态 |
| **Deployment** | 期望副本数；Replica Controller 据此创建/删除 Pod |

## 前置条件

- **Go 1.21+**
- **Docker**（用于运行容器；需在 PATH 中可执行 `docker`）

## 快速开始

### 1. 编译并启动控制平面（单节点 all-in-one）

```bash
go build -o controlplane ./cmd/controlplane
./controlplane
```

默认会：

- 启动 API Server：`http://localhost:8080`
- 注册本机为节点 `node1`
- 启动 Scheduler、Replica Controller、Node Agent（若 Docker 可用）

### 2. 通过 API 操作

**创建 Deployment（期望 3 个 nginx 副本）**

```bash
curl -X POST http://localhost:8080/api/v1/deployments \
  -H "Content-Type: application/json" \
  -d '{"name":"nginx","image":"nginx:latest","replicas":3}'
```

**查看 Pod 列表**

```bash
curl http://localhost:8080/api/v1/pods
```

**查看节点**

```bash
curl http://localhost:8080/api/v1/nodes
```

**直接创建单个 Pod（不经过 Deployment）**

```bash
curl -X POST http://localhost:8080/api/v1/pods \
  -H "Content-Type: application/json" \
  -d '{"name":"busybox","image":"busybox:latest"}'
```

流程简述：Deployment 写入 Store → Replica Controller 发现副本不足 → 创建 Pod → Scheduler 为 Pod 分配 Node → Node Agent 在本机用 `docker run` 启动容器。

## API 一览

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/pods` | 列表 Pod |
| POST | `/api/v1/pods` | 创建 Pod |
| GET | `/api/v1/pods/{id}` | 获取 Pod |
| DELETE | `/api/v1/pods/{id}` | 删除 Pod |
| GET | `/api/v1/nodes` | 列表 Node |
| POST | `/api/v1/nodes` | 注册 Node |
| GET | `/api/v1/nodes/{name}` | 获取 Node |
| GET | `/api/v1/deployments` | 列表 Deployment |
| POST | `/api/v1/deployments` | 创建 Deployment |
| GET | `/api/v1/deployments/{id}` | 获取 Deployment |
| DELETE | `/api/v1/deployments/{id}` | 删除 Deployment |

## 项目结构

```
k8s-scratch-build/
├── cmd/
│   └── controlplane/     # 控制平面入口（API + Scheduler + Controller + Node Agent）
├── pkg/
│   ├── api/              # 类型定义（Pod, Node, Deployment）
│   ├── apiserver/        # HTTP REST API
│   ├── store/            # 内存状态存储（类 etcd 简化）
│   ├── scheduler/        # 调度器（Best Fit）
│   ├── controller/       # Replica Controller 调和循环
│   ├── nodeagent/        # 节点代理，拉取 Pod 并调容器运行时
│   └── runtime/          # 容器运行时（Docker CLI）
├── go.mod
└── README.md
```

## 与真实 Kubernetes 的对比

| 本实现 | 真实 K8s |
|--------|-----------|
| 内存键值 Store | etcd + 共识（如 Raft） |
| 单节点 Node Agent | Kubelet 每节点一个 |
| `docker run` | containerd / CRI-O / CRI |
| 简单 Best Fit 调度 | 多调度器、亲和性、资源请求/限制 |
| 无网络抽象 | CNI、Service、DNS |
| 无 RBAC/Admission | 完整鉴权与准入链 |

## 扩展方向（路线图后续阶段）

1. **多节点**：独立 Node Agent 进程，通过 HTTP 向 API Server 拉取分配给本节点的 Pod。
2. **分布式状态**：用 Raft 实现多副本 Store 或接入 etcd。
3. **网络**：Pod IP、Service 与简单负载均衡（iptables 或 proxy）。
4. **资源**：调度时考虑 CPU/Memory 请求与限制。

## License

MIT
