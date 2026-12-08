# 确保插件在 PATH 里（当前会话生效）
$env:PATH += ";$(go env GOPATH)\bin"

# HTML 版
protoc -I idl --doc_out=docs --doc_opt=html,api.html task/task.proto user/user.proto

# Markdown 版（把 html,api.html 换成 markdown,api.md）
protoc -I idl --doc_out=docs --doc_opt=markdown,api.md task/task.proto user/user.proto