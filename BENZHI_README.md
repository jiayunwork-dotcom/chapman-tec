# chapman-tec 是 Go 编写的电离层 Chapman 层电子密度剖面与垂直 TEC（TECU）核算命令行工具，带 HTTP 核算 API

用户以 JSON 场景给出峰值密度 Nm、峰值高度 hm、标高 H 与太阳天顶角 χ，程序输出 Ne(h) 剖面与从地面到顶高的垂直 TEC 积分。

## 构建 / 运行 / 测试

```text
go build ./...
go run . profile example/noon-f2.json
go test ./...
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
