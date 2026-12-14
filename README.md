# DeskGear 桌面外设管家

[![CI](https://github.com/swtmaxx/deskgear-go/actions/workflows/build.yml/badge.svg)](https://github.com/swtmaxx/deskgear-go/actions/workflows/build.yml)
[![Release](https://img.shields.io/github/v/release/swtmaxx/deskgear-go)](https://github.com/swtmaxx/deskgear-go/releases/latest)
[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License](https://img.shields.io/github/license/swtmaxx/deskgear-go)](LICENSE)

基于 **Go + [MyGo](https://github.com/egoist/mygo) 原生 GPU UI** 构建的 Windows 轻量桌面外设控制台（Direct3D 11 渲染，纯 Go 无 CGo，无需 WebView2 / Electron），用一个轻量程序统一管理桌面多品牌无线与有线外设。

---

## 下载与安装

前往 [GitHub Releases](https://github.com/swtmaxx/deskgear-go/releases/latest) 下载最新版本：

- **Windows 安装版（推荐）**：`deskgear-setup-<version>-amd64.exe`（NSIS 安装包，支持覆盖升级）
- **Windows 绿色便携版**：`DeskGear.exe`（单文件免安装，内置图标资源，直接运行）

---

## 支持设备与功能

### 1. vivo TWS 3e 蓝牙耳机（Windows 蓝牙 RFCOMM 直连）
- 自动从 Windows 注册表识别已配对耳机 MAC 地址
- 实时左耳 / 右耳 / 充电盒电量、充电状态、在耳/盒内状态及固件/芯片信息
- 降噪模式切换（降噪开启 / 关闭 / 通透模式）、DeepX 5 档音效
- 佩戴检测开关、查找耳机响铃、左右耳双击手势与长按降噪循环自定义

### 2. 迈从 G87 机械键盘（USB / 2.4G HID 直连）
- 实时键盘电量查询
- 16 种灯效模式切换、背光开关、0–4 档亮度调节
- 回报率（250 / 500 / 1000 Hz）、低延迟模式、锁 Win 键、Win/Mac 布局切换与无线自动休眠时间

### 3. ATK A9 NK 鼠标（有线 / 2.4G HID 直连）
- 实时电量、充电状态、电池电压（mV）与固件版本
- 4 档 DPI 切换、`100–10000 DPI` 精确滑块与数字框自定义及常用预设
- 回报率（125 / 250 / 500 / 1000 Hz）、LOD 静默高度（1mm / 2mm）、去抖延迟（0–20ms）、休眠时间、MotionSync、直线修正与波纹修正

---

## 桌面交互与系统特性

- **主面板 + 托盘 Mini 快捷浮窗**：左键点击系统托盘图标弹出紧凑浮窗查看三设备电量并快捷切换降噪、开关灯与 DPI 档位；右键弹出快捷菜单
- **后台驻留体验**：单实例锁、关闭最小化到托盘、窗口置顶、三套主题（深邃黑 / 午夜蓝 / 简约浅色）、`70%–100%` 窗口透明度调节、开机自启（`--tray`）、低电量系统通知（充电后自动重置告警状态）
- **配置存储**：默认保存在 `%APPDATA%\DeskGear\config.json`（兼容从旧版 `vivo-tws-3e` 目录自动迁移）

---

## 命令行参数（CLI）

```text
DeskGear.exe [flags]
  --tray        启动后直接最小化到系统托盘
  --mac <MAC>   指定蓝牙 MAC 地址（默认自动从注册表识别）
  --status      命令行打印当前耳机状态后退出
  --anc <0|1|2> 设置降噪：0=降噪，1=关闭，2=通透
  --eq <id>     设置音效：0=标准，1=人声，2=低音，3=高音，5=听书
  --find <0|1>  查找耳机响铃：1=响铃，0=停止
```

---

## 本地测试与交叉编译

```bash
# 运行单元测试（含竞态检测与无头 UI 测试）
go test -race -count=1 ./...

# Windows 静态检查
GOOS=windows GOARCH=amd64 go vet ./...
go tool mygo vet .

# 交叉编译 Windows 便携版与 NSIS 安装包（Linux 需安装 nsis）
go tool mygo build -platform windows/amd64
```

## 开源协议

基于 [MIT License](LICENSE) 开源。
