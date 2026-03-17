# k8s-scratch — 从零实现的类 Kubernetes 编排系统

用 Go 实现的简化版容器编排系统，**仅提供命令行（CLI）**，无 HTTP API。包含**控制平面**（Scheduler、Controller Manager、State Store）和**节点侧**（Node Agent + Docker 运行时），用于学习 K8s 的核心思想：**期望状态 + 调和循环**。

## 架构概览

```
  k8s-scratch run              k8s-scratch create/get/delete
        |                                    |
        v                                    v
+-------+---------------------------------------+--------+
|              State Store (文件 .k8s-scratch-state.json)  |
+-------+---------------------------------------+--------+
        |                                       |
  +----v-------+                    +----------v----------+
  |  Scheduler  |                    | Replica Controller  |
  +----+--------+                    +----------+----------+
       |                                        |
       +----------------+-----------------------+
                        |
                +-------v--------+
                |  Node Agent    |  + Docker CLI
                |  (单节点演示)   |
                +----------------+
```

## 前置条件

- **Go 1.21+**
- **Docker**（用于运行容器；需在 PATH 中可执行 `docker`）

## 快速开始

### 1. 编译

```bash
go build -o k8s-scratch ./cmd/k8s-scratch
```

### 2. 启动控制平面（一个终端常驻）

```bash
./k8s-scratch run
```

会启动 Scheduler、Replica Controller、Node Agent（若 Docker 可用），并通过**同一目录下的状态文件**与 CLI 共享状态（默认 `.k8s-scratch-state.json`）。

### 3. 用命令行操作（另开终端，同一目录）

**创建 Deployment（期望 3 个 nginx 副本）**

```bash
./k8s-scratch create deployment --name nginx --image nginx:latest --replicas 3
```

**查看 Pod 列表**

```bash
./k8s-scratch get pods
```

**查看节点**

```bash
./k8s-scratch get nodes
```

**创建单个 Pod**

```bash
./k8s-scratch create pod --name busybox --image busybox:latest
```

**查看单个资源（支持 -o json）**

```bash
./k8s-scratch get pod <pod-id>
./k8s-scratch get pods -o json
```

**删除**

```bash
./k8s-scratch delete pod <pod-id>
./k8s-scratch delete deployment <deployment-id>
```

流程简述：`create deployment` 将请求追加到 `.k8s-scratch-state.json.requests` → 控制平面（run）每秒读取并应用请求 → Replica Controller 发现副本不足 → 创建 Pod → Scheduler 分配 Node → Node Agent 用 `docker run` 启动容器。`get` 命令直接读取状态文件（由控制平面定期写入）。

## 命令一览

| 命令 | 说明 |
|------|------|
| `run` | 启动控制平面（scheduler、controller、node agent） |
| `create pod --name NAME --image IMAGE` | 创建 Pod |
| `create deployment --name NAME --image IMAGE [--replicas N]` | 创建 Deployment |
| `get pods` | 列出 Pod |
| `get pod <id>` | 获取单个 Pod |
| `get nodes` | 列出 Node |
| `get node <name>` | 获取单个 Node |
| `get deployments` | 列出 Deployment |
| `get deployment <id>` | 获取单个 Deployment |
| `delete pod <id>` | 删除 Pod |
| `delete deployment <id>` | 删除 Deployment |

全局选项（可与任意子命令同用）：

- `--state-file <path>`：状态文件路径（默认 `.k8s-scratch-state.json`）。**CLI 与 `run` 必须使用同一路径才能共享状态**（通常同目录、同默认值即可）。

`get` 子命令支持 `-o json` 输出。

## 项目结构

```
k8s-scratch-build/
├── cmd/
│   └── k8s-scratch/        # CLI 入口（run / create / get / delete）
│       └── cmd/             # 子命令
├── pkg/
│   ├── api/                 # 类型定义（Pod, Node, Deployment）
│   ├── store/               # 状态存储（内存 + 文件持久化）
│   ├── scheduler/           # 调度器（Best Fit）
│   ├── controller/          # Replica Controller 调和循环
│   ├── nodeagent/           # 节点代理，拉取 Pod 并调容器运行时
│   └── runtime/             # 容器运行时（Docker CLI）
├── go.mod
└── README.md
```

## 与真实 Kubernetes 的对比

| 本实现 | 真实 K8s |
|--------|-----------|
| 文件状态 + CLI | API Server + etcd |
| 单节点 Node Agent | Kubelet 每节点一个 |
| `docker run` | containerd / CRI-O / CRI |
| 简单 Best Fit 调度 | 多调度器、亲和性、资源请求/限制 |
| 无网络抽象 | CNI、Service、DNS |

## License

MIT
