package main_http

import (
	"encoding/json"
	"net/http"
)

type Device struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

var devices = []Device{{Name: "AP1", Price: 1000}, {Name: "AP2", Price: 2000}}

func main() {
	http.HandleFunc("/api/devices", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(devices)
		case http.MethodPost:
			var d Device
			if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
				http.Error(w, "bad json", http.StatusBadRequest)
				return
			}
			devices = append(devices, d)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(d)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	http.ListenAndServe(":8080", nil)
}

// PS F:\MY\study> curl.exe http://localhost:8080/api/devices
// [{"name":"AP1","price":1000},{"name":"AP2","price":2000}]
// PS F:\MY\study> curl.exe -X POST http://localhost:8080/api/devices -H "Content-Type: application/json" -d '{\"name\":\"AP3\",\"price\":50}'
// {"name":"AP3","price":50}
// PS F:\MY\study> curl.exe http://localhost:8080/api/devices
// [{"name":"AP1","price":1000},{"name":"AP2","price":2000},{"name":"AP3","price":50}]

/* ===== 验收评价（2026-11-10）· 阶段 6 第一课 net/http 裸写 =====
【覆盖度】6 项任务清单对账
✅ Device 结构体 + json tag；包级 var devices 初始 2 条
✅ http.HandleFunc("/api/devices", ...) 注册匿名 handler
✅ switch r.Method 三路分发：GET / POST / default(405)
✅ GET：先 Set Content-Type 再 Encode
✅ POST：Decode(&d) 失败 → http.Error + return → append → 回显
✅ 两终端实测：2 条 → POST 后 3 条（输出已留档在上方注释）
❌ 未做：log.Fatal(http.ListenAndServe(...))，返回值被丢弃
❌ 未做：选做的 GET /api/devices/{id} 路径参数
❌ 未做：负例实测（400 bad json / 405 method not allowed）
❌ 未答：思考题「并发 append 安全吗」

【亮点】
1. 用 http.MethodGet / http.MethodPost 常量而非字面量 "GET"，拼错会编译报错
2. POST 的 return 紧跟在 http.Error 之后——这套代码里最容易漏的一行
3. Decode(&d) 传指针：解到 d 本体而不是副本
4. 主动加了 201 + 回显 JSON，超出任务要求
5. 顺序正确：Set 头 → WriteHeader(201) → Encode（Encode 会隐式写 200，先写 201 才生效）
6. 把真实 curl 输出贴进注释留档，比只写「跑通了」有说服力

【问题与建议】
1.（最该改）http.ListenAndServe 的返回值被丢弃。端口被占用时进程会静默退出，
   你只会看到 curl: (7) Failed to connect，看不出原因。改成：
       log.Fatal(http.ListenAndServe(":8080", nil))
   需要 import "log"。
2. 负例必须实测：curl.exe -X POST ... -d 'not-json' 期望 400；
   curl.exe -X PUT ... 期望 405。这两个分支的 return / default 是最容易写错的。
3. 路径参数（选做）没做：Go 1.22+ 用 "GET /api/devices/{id}" + r.PathValue("id")。

【思考题：并发 append 安全吗？不安全。】
append 不是原子操作，内部依次做：读 len/cap → 判断扩容（可能 malloc + copy + 改 slice header）
→ 写新元素 → 改 len。net/http 每个连接一个 goroutine，两个 POST 同时到达时：
  · 都读到旧 len → 写同一位置 → 丢一条
  · 一个已扩容、另一个还在写旧数组 → 写到废弃内存 → 丢数据
  · slice header 三字段（ptr/len/cap）读写不同步 → 极端情况崩溃
GET 的 Encode(devices) 也在并发读同一个 header，同样算 data race。
修法（下节课前自己补）：加 sync.Mutex 保护 append 和 Encode；读多写少用 sync.RWMutex。
验证手段：go run -race . 再并发发请求，会报 DATA RACE。

【一个易错点纠正】
服务端不需要 defer r.Body.Close()——net/http 在 handler 返回后自动关闭请求体。
需要手动 Close 的是客户端：resp, _ := http.Get(url) 之后必须 defer resp.Body.Close()。
===== 验收评价结束 ===== */
