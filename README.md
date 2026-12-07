# Go 网络编程：从端口到 HTTP

码神AI课程配套源码，使用 Go 1.25.7 与标准库。

`cmd` 包含地址、监听、TCP回显、消息分帧、取消读取、DNS、TLS及HTTP的命令入口。
`checkpoints/01` 至 `checkpoints/10` 保存各篇完成时的代码，方便对照差异。

在仓库根目录执行：

```text
go test ./...
go vet ./...
```

TLS练习证书由 `go run ./cmd/certgen -dir tls-certs` 在本机生成。
生成目录已在 `.gitignore` 中排除，不要上传自己的私钥。

DNS练习只绑定回环地址，`.test` 与 `192.0.2.10` 均为教学数据。
TCP、TLS和HTTP命令分别使用不同协议，参数与操作顺序参照课程对应文章。
