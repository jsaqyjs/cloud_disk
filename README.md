# CloudDisk
> 基于go-zero,gorm实现，初始化需要安装好go-zero的需求。
> 上传平台华为云
使用到的命令
```text
#创建API服务
goctl api  new  core
cd  core  &&go  mod tidy
#启动服务
go run core.go -f etc/core-api.yaml
#使用api文件生成代码
goctl api go -api core.api -dir . -style go_zero
```
