# lab3
## 一、项目设计
采用三级架构 表示层(handle)+业务逻辑层(service)+数据访问层(dal)
使用hertz + mysql + redis  
结构图
```
npx -y tree-cli -l (2 or 3) -d --ignore '.git,.idea,node_modules'
```

```
├── biz
|  ├── dal
|  ├── handler
|  |  ├── task
|  |  └── user
|  ├── model
|  ├── mw
|  |  ├── jwt
|  |  └── redis
|  ├── router
|  |  ├── common
|  |  ├── task
|  |  └── user
|  └── service
|     ├── task
|     └── user
├── idl
|  ├── task
|  └── user
└── pkg
```  

## 二、接口文档
```
go run cmd\apidoc\main.go
```
或者打开 docs\api.html

## 三、
返回格式
```
Response {
  int32 status;
  item;
  string msg;
  string error;
}
```

## 四、redis
做了一半redis读优化，还没做写优化
