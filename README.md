# chapman-tec

chapman-tec 是一个电离层 Chapman 层电子密度与垂直 TEC 核算工具。用户给出峰值电子密度 Nm、峰值高度 hm、标高 H 和太阳天顶角 χ（JSON 场景文件），程序按 Ne(h) = Nm·exp[0.5·(1−z−secχ·e⁻ᶻ)]（z=(h−hm)/H）给出完整剖面，并把地面到顶高的垂直电子含量积成 TECU（1 TECU = 10¹⁶ m⁻²）。

它解决的是电离层剖面内核问题：峰值必须在 hm、天顶角增大时峰值必须下降、积分必须来自真实剖面的自适应细化而非拍脑袋的 Nm×H 系数。参数非法（Nm≤0、H≤0、hm 低于地面、χ≥90° 夜间角）一律报错退出，不收敛的积分也会被明确报告，不会静默输出错数。它不是 GNSS 几何 DOP 计算器，也不是空间天气展示看板。

## 用法

```bash
go run . profile example/noon-f2.json
```

输出峰位、Ne(hm) 与垂直 TEC：

```
== Peak ==
  analytic peak at 300.0 km, Ne = 1.000000e+12 m^-3
  numeric  peak at 300.0 km, Ne = 1.000000e+12 m^-3
== Vertical TEC ==
  TEC = 28.774 TECU (2.877e+17 m^-2)
```

其余子命令：

```bash
go run . sample example/noon-f2.json -steps=21     # Ne(h) 剖面表
go run . sample example/noon-f2.json -normalize     # 归一化 Ne/Nm 剖面
go run . validate example/noon-f2.json              # 只校验参数
go run . compare example/noon-f2.json               # 四条交叉规则自检
echo '{"nm":1e12,"hm_km":300,"h_km":70}' | go run . profile -
```

`-` 表示从 stdin 读 JSON。非法输入（缺字段、坏 JSON、非法参数）写到 stderr 并返回非零退出码。

### HTTP 服务

`chapman-tec -http :8080` 启动核算 API，请求体统一为 `{"scenario": <场景 JSON>}`（sample 另带 `from_km/to_km/steps/normalize`）：

- `GET /health` 健康检查；
- `POST /api/profile` 返回峰位、峰密度、垂直 TEC 与层形状诊断；
- `POST /api/sample` 返回 Ne(h) 剖面采样；
- `POST /api/compare` 返回四条交叉规则自查结果。

## 场景文件

| 字段 | 含义 | 默认 |
|------|------|------|
| `nm` | 峰值电子密度（m⁻³），必填 | — |
| `hm_km` | 峰值高度（km），必填 | — |
| `h_km` | 标高 H（km），必填 | — |
| `chi_deg` | 太阳天顶角（°） | 0 |
| `ground_km` | 地面高度（km） | 0 |
| `top_km` | 积分顶高（km） | 1000 |
| `tolerance` | 积分收敛容差（相对） | 1e-4 |
| `max_depth` | 细化轮数上限 | 24 |
| `min_segments` | 初始 Simpson 段数 | 8 |

`example/noon-f2.json` 是正午 F2 层：Nm=1e12 m⁻³、hm=300 km、H=70 km，χ=0，TEC 约 28.8 TECU。

## 关键约定

- **单位**：内部全部使用 SI（m、m⁻³），TEC 输出为 TECU。积分用复合 Simpson，步长反复加密直到再加密变化小于容差，失败时报 `NotConvergedError`。
- **峰值**：解析峰（hm + H·ln secχ）与黄金分割数值峰同时输出并互相核对。
- **交叉规则**（`compare`）：Nm×2 ⇒ 剖面与 TEC 都 ×2；H×2 ⇒ 峰仍在 hm、层变厚（FWHM×2）、TEC 近似 ×2；hm 抬高 ⇒ 峰位跟着走；χ 0→60° ⇒ 峰值降为 √cos60≈0.707。H×2 时积分顶自动抬高到能装下加厚的层，避免把截断当成物理。
- **失败可见**：所有错误沿调用链返回，CLI 在 stderr 输出具体文案（哪个参数非法、什么值）并以非零码退出。

## 构建与测试

```bash
go build ./...
go test ./...
```

纯标准库，无第三方依赖，`CGO_ENABLED=0` 可静态编译。Docker 镜像见 `Dockerfile`（单阶段，`FROM golang:1.21-alpine`）。

## 目录结构

```
main.go                   # 入口：子命令分发
internal/chapman/         # Chapman 剖面、峰值与峰形诊断
internal/tec/             # 自适应 TEC 积分与解析对照
internal/model/           # 场景 JSON、交叉规则、报告
internal/app/             # CLI 接线
example/                  # 离线算例
```
