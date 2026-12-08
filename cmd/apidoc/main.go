// Command apidoc 从 idl/*.proto 生成 OpenAPI 3.0 文档。
//
// 用法（在项目根目录执行）：
//
//	go run ./cmd/apidoc
//
// 生成结果写入 docs/openapi.json，Swagger UI 挂载在 /swagger/index.html。
//
// 工作原理：先用 protoc 把 proto 编译成 FileDescriptorSet（含源码注释），
// 再解析 Hz 的 api.* 自定义注解（api.get/api.post/api.path...），
// 自动推导出每个接口的路径、请求参数来源和请求/响应结构。
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

// Hz api.proto 中自定义扩展的字段编号，见 idl/api.proto。
const (
	extRawBody protowire.Number = 50101
	extQuery   protowire.Number = 50102
	extHeader  protowire.Number = 50103
	extCookie  protowire.Number = 50104
	extBody    protowire.Number = 50105
	extPath    protowire.Number = 50106
	extForm    protowire.Number = 50108

	extGet     protowire.Number = 50201
	extPost    protowire.Number = 50202
	extPut     protowire.Number = 50203
	extDelete  protowire.Number = 50204
	extPatch   protowire.Number = 50205
	extOptions protowire.Number = 50206
	extHead    protowire.Number = 50207
)

var httpMethods = map[protowire.Number]string{
	extGet:     "get",
	extPost:    "post",
	extPut:     "put",
	extDelete:  "delete",
	extPatch:   "patch",
	extOptions: "options",
	extHead:    "head",
}

// 需要生成文档的 proto 文件（其余如 api.proto、google 内置 proto 跳过）。
var targetFiles = map[string]bool{
	"task.proto":   true,
	"user.proto":   true,
	"common.proto": true,
}

// 需要 JWT 鉴权的 service，用于给接口打上 security 标记。
var securedServices = map[string]bool{
	"task.TaskService": true,
}

type msgInfo struct {
	file string
	path []int32
	desc *descriptorpb.DescriptorProto
}

type generator struct {
	set      *descriptorpb.FileDescriptorSet
	msgs     map[string]*msgInfo          // key: 全限定名，如 ".task.TaskResponse"
	comments map[string]map[string]string // file -> "4,0,2,1" -> 注释
}

func main() {
	descPath := filepath.Join(os.TempDir(), "lab3_api_desc.pb")
	if err := runProtoc(descPath); err != nil {
		fail("protoc 执行失败（请确认已安装 protoc 并在 PATH 中）: %v", err)
	}
	defer os.Remove(descPath)

	raw, err := os.ReadFile(descPath)
	if err != nil {
		fail("读取 descriptor set 失败: %v", err)
	}
	var set descriptorpb.FileDescriptorSet
	if err := proto.Unmarshal(raw, &set); err != nil {
		fail("解析 descriptor set 失败: %v", err)
	}

	g := &generator{
		set:      &set,
		msgs:     map[string]*msgInfo{},
		comments: map[string]map[string]string{},
	}
	g.index()

	spec, count := g.buildSpec()
	out, err := json.MarshalIndent(spec, "", "  ")
	if err != nil {
		fail("序列化 OpenAPI 失败: %v", err)
	}
	if err := os.MkdirAll("docs", 0o755); err != nil {
		fail("创建 docs 目录失败: %v", err)
	}
	target := filepath.Join("docs", "openapi.json")
	if err := os.WriteFile(target, append(out, '\n'), 0o644); err != nil {
		fail("写入 %s 失败: %v", target, err)
	}
	fmt.Printf("已生成 %s，共 %d 个接口\n", target, count)
	fmt.Println("启动服务后访问 http://localhost:8888/swagger/index.html")
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

func runProtoc(out string) error {
	cmd := exec.Command("protoc",
		"-I", "idl",
		"--include_imports",
		"--include_source_info",
		"--descriptor_set_out="+out,
		"task/task.proto",
		"user/user.proto",
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func isTarget(name string) bool {
	return targetFiles[path.Base(name)]
}

// index 收集消息定义和源码注释，建立全限定名 -> 描述符的索引。
func (g *generator) index() {
	for _, f := range g.set.GetFile() {
		if !isTarget(f.GetName()) {
			continue
		}
		comments := map[string]string{}
		for _, loc := range f.GetSourceCodeInfo().GetLocation() {
			if c := strings.TrimSpace(loc.GetLeadingComments()); c != "" {
				comments[pathKey(loc.GetPath())] = c
			}
		}
		g.comments[f.GetName()] = comments

		prefix := ""
		if pkg := f.GetPackage(); pkg != "" {
			prefix = "." + pkg
		}
		g.indexMessages(f.GetName(), prefix, f.GetMessageType(), nil)
	}
}

func (g *generator) indexMessages(file, prefix string, msgs []*descriptorpb.DescriptorProto, parent []int32) {
	for i, m := range msgs {
		p := append(append([]int32{}, parent...), 4, int32(i))
		fqn := prefix + "." + m.GetName()
		g.msgs[fqn] = &msgInfo{file: file, path: p, desc: m}
		g.indexMessages(file, fqn, m.GetNestedType(), p)
	}
}

func pathKey(p []int32) string {
	parts := make([]string, len(p))
	for i, v := range p {
		parts[i] = fmt.Sprint(v)
	}
	return strings.Join(parts, ",")
}

func (g *generator) comment(file string, p []int32) string {
	return g.comments[file][pathKey(p)]
}

// unknownOpts 读取 MessageOptions/FieldOptions 中的自定义扩展。
// 生成器中未注册 api.proto 的 Go 扩展，因此这些值会落在 unknown fields 中。
func unknownOpts(m proto.Message) map[protowire.Number]string {
	res := map[protowire.Number]string{}
	if m == nil {
		return res
	}
	b := m.ProtoReflect().GetUnknown()
	for len(b) > 0 {
		num, typ, n := protowire.ConsumeTag(b)
		if n < 0 {
			break
		}
		b = b[n:]
		if typ == protowire.BytesType {
			v, n := protowire.ConsumeBytes(b)
			if n < 0 {
				break
			}
			res[num] = string(v)
			b = b[n:]
			continue
		}
		n = protowire.ConsumeFieldValue(num, typ, b)
		if n < 0 {
			break
		}
		b = b[n:]
	}
	return res
}

func (g *generator) buildSpec() (map[string]any, int) {
	schemas := map[string]any{}
	for fqn, info := range g.msgs {
		schemas[strings.TrimPrefix(fqn, ".")] = g.buildMessageSchema(fqn, info)
	}

	paths := map[string]any{}
	count := 0
	for _, f := range g.set.GetFile() {
		if !isTarget(f.GetName()) {
			continue
		}
		for si, svc := range f.GetService() {
			for mi, method := range svc.GetMethod() {
				op, uri, verb, ok := g.buildOperation(f, si, mi, svc.GetName(), method)
				if !ok {
					continue
				}
				item, _ := paths[uri].(map[string]any)
				if item == nil {
					item = map[string]any{}
					paths[uri] = item
				}
				item[verb] = op
				count++
			}
		}
	}

	return map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":       "Lab3 任务管理 API",
			"version":     "1.0.0",
			"description": "由 idl/*.proto 自动生成。修改 proto 后执行 go run ./cmd/apidoc 重新生成。",
		},
		"paths": paths,
		"components": map[string]any{
			"schemas": schemas,
			"securitySchemes": map[string]any{
				"bearerAuth": map[string]any{
					"type":         "http",
					"scheme":       "bearer",
					"bearerFormat": "JWT",
					"description":  "登录接口返回的 token，填写时无需手动加 Bearer 前缀（Swagger UI 会自动补）。",
				},
			},
		},
	}, count
}

func (g *generator) buildOperation(
	f *descriptorpb.FileDescriptorProto,
	si, mi int,
	serviceName string,
	m *descriptorpb.MethodDescriptorProto,
) (map[string]any, string, string, bool) {
	opts := unknownOpts(m.GetOptions())

	verb, rawPath := "", ""
	for ext, v := range httpMethods {
		if p, ok := opts[ext]; ok {
			verb, rawPath = v, p
			break
		}
	}
	if verb == "" || rawPath == "" {
		return nil, "", "", false
	}

	serviceFQN := f.GetPackage() + "." + serviceName
	op := map[string]any{
		"operationId": m.GetName(),
		"tags":        []string{serviceName},
	}
	if c := g.comment(f.GetName(), []int32{6, int32(si), 2, int32(mi)}); c != "" {
		lines := strings.Split(c, "\n")
		op["summary"] = strings.TrimSpace(lines[0])
		op["description"] = c
	}

	// 请求参数：按字段注解决定来源
	params := []any{}
	bodyProps := map[string]any{}
	bodyCount, totalFields := 0, 0
	reqInfo := g.msgs[m.GetInputType()]
	if reqInfo != nil {
		for fi, fd := range reqInfo.desc.GetField() {
			totalFields++
			fieldPath := append(append([]int32{}, reqInfo.path...), 2, int32(fi))
			schema := g.fieldSchema(fd, reqInfo.file, fieldPath)

			fo := unknownOpts(fd.GetOptions())
			switch {
			case hasKey(fo, extPath):
				name := fo[extPath]
				if name == "" {
					name = fd.GetName()
				}
				params = append(params, param(name, "path", true, schema))
			case hasKey(fo, extQuery), hasKey(fo, extForm):
				params = append(params, param(fd.GetName(), "query", false, schema))
			case hasKey(fo, extHeader):
				name := fo[extHeader]
				if name == "" {
					name = fd.GetName()
				}
				params = append(params, param(name, "header", false, schema))
			case hasKey(fo, extCookie):
				params = append(params, param(fd.GetName(), "cookie", false, schema))
			case hasKey(fo, extBody), hasKey(fo, extRawBody):
				bodyProps[fd.GetName()] = schema
				bodyCount++
			case verb == "get" || verb == "delete" || verb == "head" || verb == "options":
				params = append(params, param(fd.GetName(), "query", false, schema))
			default:
				bodyProps[fd.GetName()] = schema
				bodyCount++
			}
		}
	}
	if len(params) > 0 {
		op["parameters"] = params
	}
	if bodyCount > 0 {
		var bodySchema any
		if bodyCount == totalFields {
			bodySchema = refSchema(m.GetInputType())
		} else {
			bodySchema = map[string]any{"type": "object", "properties": bodyProps}
		}
		op["requestBody"] = map[string]any{
			"required": true,
			"content": map[string]any{
				"application/json": map[string]any{"schema": bodySchema},
			},
		}
	}

	op["responses"] = map[string]any{
		"200": map[string]any{
			"description": "成功",
			"content": map[string]any{
				"application/json": map[string]any{"schema": refSchema(m.GetOutputType())},
			},
		},
	}
	if securedServices[serviceFQN] {
		op["security"] = []any{map[string]any{"bearerAuth": []any{}}}
	}

	return op, toOpenAPIPath(rawPath), verb, true
}

func hasKey(m map[protowire.Number]string, k protowire.Number) bool {
	_, ok := m[k]
	return ok
}

func param(name, in string, required bool, schema map[string]any) map[string]any {
	p := map[string]any{
		"name":     name,
		"in":       in,
		"required": required,
		"schema":   schema,
	}
	if d, ok := schema["description"]; ok {
		p["description"] = d
		delete(schema, "description")
	}
	return p
}

func refSchema(fqn string) map[string]any {
	name := strings.TrimPrefix(fqn, ".")
	if name == "" {
		return map[string]any{"type": "string"}
	}
	return map[string]any{"$ref": "#/components/schemas/" + name}
}

// toOpenAPIPath 把 Hz 的 :id 写法转换为 OpenAPI 的 {id}。
func toOpenAPIPath(p string) string {
	parts := strings.Split(p, "/")
	for i, s := range parts {
		if strings.HasPrefix(s, ":") {
			parts[i] = "{" + s[1:] + "}"
		}
	}
	return strings.Join(parts, "/")
}

func (g *generator) buildMessageSchema(fqn string, info *msgInfo) map[string]any {
	props := map[string]any{}
	for fi, fd := range info.desc.GetField() {
		fieldPath := append(append([]int32{}, info.path...), 2, int32(fi))
		props[fd.GetName()] = g.fieldSchema(fd, info.file, fieldPath)
	}
	s := map[string]any{
		"type":       "object",
		"properties": props,
	}
	if c := g.comment(info.file, info.path); c != "" {
		s["description"] = c
	}
	return s
}

func (g *generator) fieldSchema(fd *descriptorpb.FieldDescriptorProto, file string, p []int32) map[string]any {
	var s map[string]any
	switch fd.GetType() {
	case descriptorpb.FieldDescriptorProto_TYPE_MESSAGE,
		descriptorpb.FieldDescriptorProto_TYPE_GROUP:
		s = refSchema(fd.GetTypeName())
	case descriptorpb.FieldDescriptorProto_TYPE_BOOL:
		s = map[string]any{"type": "boolean"}
	case descriptorpb.FieldDescriptorProto_TYPE_BYTES:
		s = map[string]any{"type": "string", "format": "byte"}
	case descriptorpb.FieldDescriptorProto_TYPE_DOUBLE,
		descriptorpb.FieldDescriptorProto_TYPE_FLOAT:
		s = map[string]any{"type": "number"}
	case descriptorpb.FieldDescriptorProto_TYPE_INT64,
		descriptorpb.FieldDescriptorProto_TYPE_SINT64,
		descriptorpb.FieldDescriptorProto_TYPE_SFIXED64,
		descriptorpb.FieldDescriptorProto_TYPE_UINT64,
		descriptorpb.FieldDescriptorProto_TYPE_FIXED64:
		s = map[string]any{"type": "integer", "format": "int64"}
	case descriptorpb.FieldDescriptorProto_TYPE_INT32,
		descriptorpb.FieldDescriptorProto_TYPE_SINT32,
		descriptorpb.FieldDescriptorProto_TYPE_SFIXED32,
		descriptorpb.FieldDescriptorProto_TYPE_UINT32,
		descriptorpb.FieldDescriptorProto_TYPE_FIXED32:
		s = map[string]any{"type": "integer", "format": "int32"}
	case descriptorpb.FieldDescriptorProto_TYPE_ENUM:
		s = map[string]any{"type": "string"}
	default:
		s = map[string]any{"type": "string"}
	}

	if fd.GetLabel() == descriptorpb.FieldDescriptorProto_LABEL_REPEATED {
		s = map[string]any{"type": "array", "items": s}
	} else if fd.GetProto3Optional() {
		// proto3 optional 生成指针字段，0 值也会出现在 JSON 中
		s["nullable"] = true
	}
	if c := g.comment(file, p); c != "" {
		s["description"] = c
	}
	return s
}
