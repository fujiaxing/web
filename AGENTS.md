# Agent 指南

## 构建与运行
- `go run main.go` - 启动服务，监听端口 9000
- `go mod tidy` - 首次运行前同步依赖

## 关键文件
- `main.go` - 单入口文件；路由、SMTP 邮件、嵌入式资源
- `utils/image_optimizer.go` - 批量 WebP 转换工具
- `optimize_images.go` - 运行图片优化脚本
- `config.json` - SMTP 凭证（敏感文件）

## 架构
- 静态资源通过 `//go:embed html templates` 编译时嵌入
- 模板：`templates/*.tmpl`、`templates/partials/*.tmpl`
- 图片通过 `/images/*filepath` 提供访问，支持 `?q=` 质量参数
- 图片 >5MB 跳过压缩；>3000px 跳过动态处理
- 咨询提交保存至 `consultations.json`，同时异步发送邮件

## 添加页面
1. 在 `templates/` 创建 `<页面名>.tmpl`
2. 在 `main.go` 添加 `r.GET("/<路径>", ...)`

## 技术栈
- Go 1.26+
- Gin 框架
- 无测试套件，无 CI