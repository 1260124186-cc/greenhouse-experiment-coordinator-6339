# greenhouse-experiment-coordinator-6339 Docker 交付说明

基于 Go 实现的温室实验协同 API 服务，一款后端服务，处理温室实验创建、培养过程观测、风险提示确认与研究摘要导出。

## 项目概览
- Greenhouse Experiment Coordinator is a Go HTTP service for research teams that coordinate plant-cultivation experiments. Experiment leads define protocols and start runs, greenhous
- Go module: `greenhouse-experiment-coordinator`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/server
```

## Docker 构建

```bash
./build_benzhi_docker.sh greenhouse-experiment-coordinator-6339-benzhi linux/amd64
docker run --rm -it greenhouse-experiment-coordinator-6339-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `12`, `18`, `25`, `8080`
