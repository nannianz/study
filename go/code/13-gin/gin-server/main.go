package main

import (
	"strconv"

	"log"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type DeviceReq struct {
	Name  string `json:"name" binding:"required"`
	Price int    `json:"price" binding:"min=0"`
}

func main() {
	r := gin.Default()

	// 耗时中间件
	r.Use(func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Printf("%s %s %v %v", c.Request.Method, c.Request.URL.Path, time.Since(start), c.Writer.Status())
	})
	// token 校验中间件（组内只拦 /api/v1 所有路由）
	api := r.Group("/api/v1")
	api.Use(func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token != "bearer 12345" {
			c.AbortWithStatusJSON(401, gin.H{"error": "unauthorized"})
			return
		}
		c.Next()
	})
	{
		api.GET("/devices", listDevices)
		api.GET("/devices/:id", getDevice)
		api.POST("/devices", createDevice)
		api.PUT("/devices/:id", updateDevice)
	}
	r.Run(":8080")
}

type Device struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Price int    `json:"price"`
}

var devices = []Device{
	{ID: "ap-1", Name: "AP1", Price: 100},
	{ID: "ap-2", Name: "AP2", Price: 200},
}

func listDevices(g *gin.Context) {
	q := strings.ToLower(g.Query("q"))
	items := make([]Device, 0, len(devices))
	for _, d := range devices {
		if q == "" || strings.Contains(strings.ToLower(d.Name), q) {
			items = append(items, d)
		}
	}
	g.JSON(200, gin.H{
		"q":     q,
		"items": items,
	})
}

func getDevice(g *gin.Context) {
	id := g.Param("id")
	for _, d := range devices {
		if d.ID == id {
			g.JSON(200, d)
			return
		}
	}

}

func createDevice(g *gin.Context) {
	var req DeviceReq
	if err := g.BindJSON(&req); err != nil {
		g.JSON(400, gin.H{"error": err.Error()})
		return
	}
	id := "ap-" + strconv.Itoa(len(devices)+1)
	devices = append(devices, Device{ID: id, Name: req.Name, Price: req.Price})
	g.JSON(201, gin.H{
		"created": id,
		"name":    req.Name,
		"price":   req.Price,
	})
}

func updateDevice(g *gin.Context) {
	id := g.Param("id")
	var req DeviceReq
	if err := g.BindJSON(&req); err != nil {
		g.JSON(400, gin.H{"error": err.Error()})
		return
	}
	for i := range devices {
		if devices[i].ID == id {
			if req.Name != "" {
				devices[i].Name = req.Name
			}
			devices[i].Price = req.Price
		}
	}
	g.JSON(200, gin.H{
		"updated": id,
		"name":    req.Name,
		"price":   req.Price,
	})
}

// PS F:\MY\study> curl.exe  "http://localhost:8080/api/v1/devices?q=ap"
// {"items":[{"id":"ap-1","name":"AP1","price":100},{"id":"ap-2","name":"AP2","price":200}],"q":"ap"}

// PS F:\MY\study> curl.exe http://localhost:8080/api/v1/devices/ap-1
// {"id":"ap-1","name":"AP1","price":100}

// PS F:\MY\study>  curl.exe -X POST http://localhost:8080/api/v1/devices -H "Content-Type: application/json" -d '{\"name\":\"AP3\",\"price\":50}'
// {"created":"ap-3","name":"AP3","price":50}
// PS F:\MY\study> curl.exe "http://localhost:8080/api/v1/devices?q=ap"
// {"items":[{"id":"ap-1","name":"AP1","price":100},{"id":"ap-2","name":"AP2","price":200},{"id":"ap-3","name":"AP3","price":50}],"q":"ap"}

// PS F:\MY\study> curl.exe -X PUT http://localhost:8080/api/v1/devices/ap-3 -H "Content-Type: application/json" -d '{\"name\":\"AP3\",\"price\":99}'
// {"name":"AP3","price":99,"updated":"ap-3"}
// PS F:\MY\study> curl.exe "http://localhost:8080/api/v1/devices?q=ap"
// {"items":[{"id":"ap-1","name":"AP1","price":100},{"id":"ap-2","name":"AP2","price":200},{"id":"ap-3","name":"AP3","price":99}],"q":"ap"}

// PS F:\MY\study> curl.exe -H "Authorization: bearer 12345" http://localhost:8080/api/v1/devices
// {"items":[{"id":"ap-1","name":"AP1","price":100},{"id":"ap-2","name":"AP2","price":200}],"q":""}
// PS F:\MY\study> curl.exe http://localhost:8080/api/v1/devices
// {"error":"unauthorized"}

// PS F:\MY\study> curl.exe -X POST http://localhost:8080/api/v1/devices -H "Content-Type: application/json" -H "Authorization: bearer 12345" -d '{}'
// {"error":"unauthorized"}
// PS F:\MY\study> curl.exe -X PUT http://localhost:8080/api/v1/devices/ap-3 -H "Content-Type: application/json" -d '{\"name\":\"APX\",\"price\":-1}'
// {"error":"unauthorized"}
// PS F:\MY\study>

// PS F:\MY\study> curl.exe -H "Authorization: bearer 12345" "http://localhost:8080/api/v1/devices?q=ap"
// {"items":[{"id":"ap-1","name":"AP1","price":100},{"id":"ap-2","name":"AP2","price":200}],"q":"ap"}
// PS F:\MY\study> curl.exe -H "Authorization: bearer 12345" "http://localhost:8080/api/v1/devices?q=ap-1"
// {"items":[],"q":"ap-1"}
// PS F:\MY\study> curl.exe -H "Authorization: bearer 12345" "http://localhost:8080/api/v1/devices?q=AP1"
// {"items":[{"id":"ap-1","name":"AP1","price":100}],"q":"ap1"}

// PS F:\MY\study> curl.exe -X POST http://localhost:8080/api/v1/devices -H "Content-Type: application/json" -H "Authorization: bearer 12345" -d '{\"name\":\"AP3\",\"price\":50}'
// {"created":"ap-3","name":"AP3","price":50}
// PS F:\MY\study> curl.exe -H "Authorization: bearer 12345" "http://localhost:8080/api/v1/devices"
// {"items":[{"id":"ap-1","name":"AP1","price":100},{"id":"ap-2","name":"AP2","price":200},{"id":"ap-3","name":"AP3","price":50}],"q":""}

// PS F:\MY\study> curl.exe -X PUT http://localhost:8080/api/v1/devices/ap-3 -H "Content-Type: application/json" -H "Authorization: bearer 12345" -d '{\"name\":\"AP3\",\"price\":99}'
// {"name":"AP3","price":99,"updated":"ap-3"}
// PS F:\MY\study> curl.exe -H "Authorization: bearer 12345" "http://localhost:8080/api/v1/devices"
// {"items":[{"id":"ap-1","name":"AP1","price":100},{"id":"ap-2","name":"AP2","price":200},{"id":"ap-3","name":"AP3","price":99}],"q":""}
// PS F:\MY\study>

// PS F:\MY\study>  curl.exe -X PUT http://localhost:8080/api/v1/devices/ap-3 -H "Content-Type: application/json" -H "Authorization: bearer 12345" -d '{}'
// {"error":"Key: 'DeviceReq.Name' Error:Field validation for 'Name' failed on the 'required' tag"}
// PS F:\MY\study> curl.exe -X POST http://localhost:8080/api/v1/devices -H "Content-Type: application/json" -H "Authorization: bearer 12345" -d '{}'
// {"error":"Key: 'DeviceReq.Name' Error:Field validation for 'Name' failed on the 'required' tag"}
// PS F:\MY\study>

/* ===== 验收评价（2026-12-01）=====
【覆盖度 · 对照课件 6 项】
① GET 列表 + POST BindJSON → ✅ 超额：devices 改成包级共享切片，数据流真闭环
② GET /:id + ?q= 过滤 → ✅ 大小写不敏感过滤，make([]Device,0,nil) 保证空结果输出 []
③ PUT /:id → ✅
④ 耗时中间件 + token 401 → ✅ 分层次挂载：r.Use 全局、api.Use 组内
⑤ binding 负例 → ✅ BindJSON + 手动 g.JSON(400, {error: err.Error()}) 返回详细错误（课件默认是空 body，更利于调试）
⑥ curl 全流程 → ✅ 6 轮完整留档，含无 token 与带 token 两套

【亮点】
① binding tag 双用：binding:"required"/"min=0" 一个 struct 同时支撑 POST 和 PUT 的校验，没复制两份匿名 struct
② BindJSON 手动写 g.JSON(400, ...)：gin 默认只写状态码不写 body，这里主动返回 err.Error()，调试时能直接看到 "Key: 'DeviceReq.Name' failed on 'required' tag"
③ 两段中间件顺序对：先全局耗时 r.Use（覆盖所有路由），再组内 token api.Use（只拦 /api/v1/*）——真实生产 CORS/鉴权/日志都这么挂
④ curl 输出完整留档：加 token 前后的对比、q 过滤空结果、负例 400 都留了原文

【问题与建议】
① r.Run(":8080") 返回值没接：端口被占用时静默退出，改成 log.Fatal(r.Run(":8080"))（第一课 http-server 已经踩过同样的坑）
② getDevice / updateDevice 找不到 id 返回 200 空 body：循环结束后没兜底。按课件（只演示参数读取）不扣分，但真实业务会让前端以为成功了
③ len(devices)+1 生成 ID：暂时没问题（没 DELETE），但 gorm 课会用自增主键替代

【思考题评判】
中间件 c.Next() 的先序/后序段 → 耗时中间件里 start := time.Now() 在前、c.Next() 放行、log.Printf(time.Since(start)) 在后，正是洋葱模型的两段。token 中间件里 c.Next() 前的 abort 判定 + 返回，是鉴权中间件的经典写法。
===== 验收评价结束 ===== */
