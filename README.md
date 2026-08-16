# clinical-path

临床路径合规与变异检测工具。

读取临床路径定义（期望步骤序列 + 各步骤时间窗）与患者实际事件日志，
检测每例患者的 **缺失步骤 / 非预期步骤 / 顺序错乱 / 时间偏移** 变异，
输出文本或 JSON 报告。

- 退出码 `0`：全部合规
- 退出码 `1`：存在变异（或运行时错误）
- 退出码 `2`：参数缺失（用法错误）

## 用法

```
clinical-path -pathway <csv> -events <csv> [-format text|json]
```

## CSV 格式

pathway.csv:
```
step,order,earliest,latest
Admission,1,0,2
```

events.csv:
```
patient,step,timestamp
P1,Admission,2024-01-01T08:00:00Z
```

## 实现说明

纯标准库实现，离线可构建。时间窗单位为小时，相对首条事件时间计算。
