# Protocol Documentation
<a name="top"></a>

## Table of Contents

- [task/task.proto](#task_task-proto)
    - [BatchTaskResponse](#task-BatchTaskResponse)
    - [CreateTaskRequest](#task-CreateTaskRequest)
    - [ListTaskRequest](#task-ListTaskRequest)
    - [SearchTaskRequest](#task-SearchTaskRequest)
    - [TaskIdRequest](#task-TaskIdRequest)
    - [TaskListData](#task-TaskListData)
    - [TaskListResponse](#task-TaskListResponse)
    - [TaskResponse](#task-TaskResponse)
  
    - [TaskService](#task-TaskService)
  
- [user/user.proto](#user_user-proto)
    - [User](#user-User)
    - [UserLoginRequest](#user-UserLoginRequest)
    - [UserLoginResponse](#user-UserLoginResponse)
    - [UserRegisterRequest](#user-UserRegisterRequest)
    - [UserRegisterResponse](#user-UserRegisterResponse)
  
    - [UserService](#user-UserService)
  
- [Scalar Value Types](#scalar-value-types)



<a name="task_task-proto"></a>
<p align="right"><a href="#top">Top</a></p>

## task/task.proto



<a name="task-BatchTaskResponse"></a>

### BatchTaskResponse
批量操作响应（对应 serializer.Response，Data 为 {total: int}）


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| status | [int32](#int32) |  |  |
| total | [int32](#int32) |  |  |
| msg | [string](#string) |  |  |
| error | [string](#string) |  |  |






<a name="task-CreateTaskRequest"></a>

### CreateTaskRequest
创建任务请求 POST /api/v1/task


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| title | [string](#string) |  |  |
| content | [string](#string) |  |  |






<a name="task-ListTaskRequest"></a>

### ListTaskRequest
分页请求（PageNum / PageSize 通过 query 传递）


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| page_num | [int32](#int32) |  |  |
| page_size | [int32](#int32) |  |  |






<a name="task-SearchTaskRequest"></a>

### SearchTaskRequest
搜索任务请求（继承分页 &#43; info 字段）


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| info | [string](#string) |  |  |
| page_num | [int32](#int32) |  |  |
| page_size | [int32](#int32) |  |  |






<a name="task-TaskIdRequest"></a>

### TaskIdRequest
任务 ID 请求（路径参数 :id）


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | [uint32](#uint32) |  |  |






<a name="task-TaskListData"></a>

### TaskListData
任务列表数据


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| tasks | [Task](#Task) | repeated |  |
| total | [int32](#int32) |  |  |






<a name="task-TaskListResponse"></a>

### TaskListResponse
任务列表响应（对应 serializer.Response，Data 为 TaskListData）


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| status | [int32](#int32) |  |  |
| data | [TaskListData](#task-TaskListData) |  |  |
| msg | [string](#string) |  |  |
| error | [string](#string) |  |  |






<a name="task-TaskResponse"></a>

### TaskResponse
单任务响应（对应 serializer.Response，Data 为单个 Task）


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| status | [int32](#int32) |  |  |
| task | [Task](#Task) |  |  |
| msg | [string](#string) |  |  |
| error | [string](#string) |  |  |





 

 

 


<a name="task-TaskService"></a>

### TaskService


| Method Name | Request Type | Response Type | Description |
| ----------- | ------------ | ------------- | ------------|
| CreateTask | [CreateTaskRequest](#task-CreateTaskRequest) | [TaskResponse](#task-TaskResponse) | 创建任务 POST /api/v1/task |
| ShowTask | [TaskIdRequest](#task-TaskIdRequest) | [TaskResponse](#task-TaskResponse) | 查看任务 GET /api/v1/task/:id |
| CompleteTask | [TaskIdRequest](#task-TaskIdRequest) | [TaskResponse](#task-TaskResponse) | 完成任务 PUT /api/v1/task/complete/:id |
| PendingTask | [TaskIdRequest](#task-TaskIdRequest) | [TaskResponse](#task-TaskResponse) | 待办任务 PUT /api/v1/task/pending/:id |
| DeleteTask | [TaskIdRequest](#task-TaskIdRequest) | [TaskResponse](#task-TaskResponse) | 删除任务 DELETE /api/v1/task/delete/:id |
| ListTask | [ListTaskRequest](#task-ListTaskRequest) | [TaskListResponse](#task-TaskListResponse) | 任务列表 GET /api/v1/tasks |
| ShowCompletedTasks | [ListTaskRequest](#task-ListTaskRequest) | [TaskListResponse](#task-TaskListResponse) | 已完成任务 GET /api/v1/tasks/completed |
| ShowPendingTasks | [ListTaskRequest](#task-ListTaskRequest) | [TaskListResponse](#task-TaskListResponse) | 待办任务 GET /api/v1/tasks/pending |
| CompleteTasks | [ListTaskRequest](#task-ListTaskRequest) | [BatchTaskResponse](#task-BatchTaskResponse) | 全部完成 PUT /api/v1/tasks/AllComplete |
| PendingTasks | [ListTaskRequest](#task-ListTaskRequest) | [BatchTaskResponse](#task-BatchTaskResponse) | 全部待办 PUT /api/v1/tasks/AllPending |
| DeleteCompletedTasks | [ListTaskRequest](#task-ListTaskRequest) | [BatchTaskResponse](#task-BatchTaskResponse) | 删除所有已完成 DELETE /api/v1/tasks/AllCompletedDelete |
| DeletePendingTasks | [ListTaskRequest](#task-ListTaskRequest) | [BatchTaskResponse](#task-BatchTaskResponse) | 删除所有待办 DELETE /api/v1/tasks/AllPendingDelete |
| SearchTasks | [SearchTaskRequest](#task-SearchTaskRequest) | [TaskListResponse](#task-TaskListResponse) | 搜索任务 GET /api/v1/tasks/search |

 



<a name="user_user-proto"></a>
<p align="right"><a href="#top">Top</a></p>

## user/user.proto



<a name="user-User"></a>

### User
用户信息


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | [uint32](#uint32) |  |  |
| username | [string](#string) |  |  |






<a name="user-UserLoginRequest"></a>

### UserLoginRequest
登录请求


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| username | [string](#string) |  |  |
| password | [string](#string) |  |  |






<a name="user-UserLoginResponse"></a>

### UserLoginResponse
登录响应（对应 jwt LoginResponse）


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| code | [int32](#int32) |  |  |
| message | [string](#string) |  |  |
| token | [string](#string) |  |  |
| user_id | [uint64](#uint64) |  |  |






<a name="user-UserRegisterRequest"></a>

### UserRegisterRequest
注册请求


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| username | [string](#string) |  |  |
| password | [string](#string) |  |  |






<a name="user-UserRegisterResponse"></a>

### UserRegisterResponse
注册响应（对应 serializer.Response）


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| status | [int32](#int32) |  |  |
| data | [User](#user-User) |  |  |
| msg | [string](#string) |  |  |
| error | [string](#string) |  |  |





 

 

 


<a name="user-UserService"></a>

### UserService


| Method Name | Request Type | Response Type | Description |
| ----------- | ------------ | ------------- | ------------|
| UserRegister | [UserRegisterRequest](#user-UserRegisterRequest) | [UserRegisterResponse](#user-UserRegisterResponse) | 用户注册 POST /api/v1/user/register |
| UserLogin | [UserLoginRequest](#user-UserLoginRequest) | [UserLoginResponse](#user-UserLoginResponse) | 用户登录 POST /api/v1/user/login |

 



## Scalar Value Types

| .proto Type | Notes | C++ | Java | Python | Go | C# | PHP | Ruby |
| ----------- | ----- | --- | ---- | ------ | -- | -- | --- | ---- |
| <a name="double" /> double |  | double | double | float | float64 | double | float | Float |
| <a name="float" /> float |  | float | float | float | float32 | float | float | Float |
| <a name="int32" /> int32 | Uses variable-length encoding. Inefficient for encoding negative numbers – if your field is likely to have negative values, use sint32 instead. | int32 | int | int | int32 | int | integer | Bignum or Fixnum (as required) |
| <a name="int64" /> int64 | Uses variable-length encoding. Inefficient for encoding negative numbers – if your field is likely to have negative values, use sint64 instead. | int64 | long | int/long | int64 | long | integer/string | Bignum |
| <a name="uint32" /> uint32 | Uses variable-length encoding. | uint32 | int | int/long | uint32 | uint | integer | Bignum or Fixnum (as required) |
| <a name="uint64" /> uint64 | Uses variable-length encoding. | uint64 | long | int/long | uint64 | ulong | integer/string | Bignum or Fixnum (as required) |
| <a name="sint32" /> sint32 | Uses variable-length encoding. Signed int value. These more efficiently encode negative numbers than regular int32s. | int32 | int | int | int32 | int | integer | Bignum or Fixnum (as required) |
| <a name="sint64" /> sint64 | Uses variable-length encoding. Signed int value. These more efficiently encode negative numbers than regular int64s. | int64 | long | int/long | int64 | long | integer/string | Bignum |
| <a name="fixed32" /> fixed32 | Always four bytes. More efficient than uint32 if values are often greater than 2^28. | uint32 | int | int | uint32 | uint | integer | Bignum or Fixnum (as required) |
| <a name="fixed64" /> fixed64 | Always eight bytes. More efficient than uint64 if values are often greater than 2^56. | uint64 | long | int/long | uint64 | ulong | integer/string | Bignum |
| <a name="sfixed32" /> sfixed32 | Always four bytes. | int32 | int | int | int32 | int | integer | Bignum or Fixnum (as required) |
| <a name="sfixed64" /> sfixed64 | Always eight bytes. | int64 | long | int/long | int64 | long | integer/string | Bignum |
| <a name="bool" /> bool |  | bool | boolean | boolean | bool | bool | boolean | TrueClass/FalseClass |
| <a name="string" /> string | A string must always contain UTF-8 encoded or 7-bit ASCII text. | string | String | str/unicode | string | string | string | String (UTF-8) |
| <a name="bytes" /> bytes | May contain any arbitrary sequence of bytes. | string | ByteString | str | []byte | ByteString | string | String (ASCII-8BIT) |

