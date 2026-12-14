# DeskGear 桌面外设管家

基于 **Go + [MyGo](https://github.com/egoist/mygo) 原生 GPU UI** 构建的 Windows 轻量桌面外设控制台（Direct3D 11 渲染，纯 Go 无 CGo，无需 WebView2 / Electron），用一个轻量程序统一管理桌面无线外设。

## 支持设备与功能

- **vivo TWS 3e 蓝牙耳机**（Windows 蓝牙 RFCOMM 直连）
  - 实时左耳 / 右耳 / 充电盒电量、充电状态、在耳/盒内状态与固件/芯片信息
  - 降噪模式切换（降噪开启 / 关闭 / 通透模式）、DeepX 5 档音效
  - 佩戴检测开关、查找耳机响铃、左右耳双击手势与长按降噪循环自定义
- **迈从 G87 机械键盘**（USB / 2.4G HID 直连）
  - 实时键盘电量
  - 16 种灯效模式、背光开关、0–4 档亮度
  - 回报率（250 / 500 / 1000 Hz）、低延迟模式、锁 Win 键、Win/Mac 布局切换与休眠时间
- **ATK A9 NK 鼠标**（有线 / 2.4G HID 直连）
  - 实时电量、充电状态、电池电压（mV）与固件版本
  - 4 档 DPI 切换、`100–10000 DPI` 精确滑块与数字框自定义
  - 回报率（125 / 250 / 500 / 1000 Hz）、LOD 静默高度（1mm / 2mm）、去抖延迟、休眠时间、MotionSync、直线修正与波纹修正

## 桌面与命令行特性

- **主面板 + 托盘 Mini 快捷浮窗**：左键点击托盘图标弹出紧凑浮窗查看三设备电量并快捷控制，右键打开快捷菜单
- **日常驻留**：单实例锁、关闭最小化到托盘、置顶、三套主题（深邃黑 / 午夜蓝 / 简约浅色）、窗口透明度调节、开机自启（`--tray`）、低电量系统通知
- **命令行参数**：支持 `--mac`、`--status`、`--anc`、`--eq`、`--find`、`--tray`

## 本地测试与交叉编译

```bash
# 运行单元测试（含竞态检测与无头 UI 测试）
CGO_ENABLED=0 go test -race -count=1 ./...

# Windows 静态检查
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./...

# 交叉编译 Windows 便携版与 NSIS 安装包（需安装 nsis）
go tool mygo build -platform windows/amd64
```
