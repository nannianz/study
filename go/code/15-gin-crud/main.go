package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// main 只做四件事：连库、建表、装配、启动
// 不写任何业务逻辑，业务全在 storage / handlers 里
func main() {
	// ===========================================================
	// ① 连数据库
	//
	// sqlite.Open("dev.db")：相对路径！基准是「进程工作目录」
	//   在 15-gin-crud 里执行 go run . → 文件生成在 15-gin-crud/dev.db
	//   在仓库根执行         → 文件生成在仓库根，路径就错了
	//
	// TranslateError: true：把驱动原始错误翻译成 gorm 的标准错误
	//   不开：UNIQUE constraint failed: devices.name (2067)
	//   开了：gorm.ErrDuplicatedKey —— 可以用 errors.Is 精确判断
	// ===========================================================
	db, err := gorm.Open(sqlite.Open("dev.db"), &gorm.Config{
		TranslateError: true,
	})
	if err != nil {
		// 连不上数据库，后面什么都做不了，直接退出
		// log.Fatal = 打印 + os.Exit(1)
		log.Fatal("连库失败: ", err)
	}

	// ===========================================================
	// ② 自动建表
	//
	// AutoMigrate 按 struct 定义建表，已存在则只补缺失的列/索引
	// 不会删列、不会改列类型 —— 所以它是「开发期工具」，
	// 生产环境改表结构应该用专门的迁移工具（如 golang-migrate）
	// ===========================================================
	if err := db.AutoMigrate(&Device{}); err != nil {
		log.Fatal("建表失败: ", err)
	}

	// ===========================================================
	// ③ 装配：把数据库句柄交给 Store
	//
	// 这一行就是「依赖注入」：Store 自己不创建数据库连接，
	// 而是由外部创建好传进去。好处是测试时可以传一个内存库。
	// ===========================================================
	store := NewStore(db)

	// ===========================================================
	// ④ 引擎 + 中间件
	//
	// gin.Default() = gin.New() + Logger() + Recovery()
	// 这里用 gin.New() 自己装：
	//   Recovery()  ：panic 时返回 500，不让整个进程崩掉（必须有）
	//   requestID() ：给每个请求打一个 ID，方便串联日志
	//   accessLog() ：打印「方法 路径 状态码 耗时」
	// ===========================================================
	r := gin.New()
	r.Use(gin.Recovery(), requestID(), accessLog())

	// ===========================================================
	// ⑤ 前端页面
	//
	// StaticFile("/", ...) 只注册精确的 "/" 这一个路径
	// 绝对不能用 Static("/", "web") —— 它会注册 /*filepath 通配符，
	// 和下面 /api/devices 冲突，启动时直接 panic
	// ===========================================================
	r.StaticFile("/", "web/index.html")

	// ===========================================================
	// ⑥ 路由注册
	//
	// 每个路由的 handler 都是 store 的方法（方法值，method value）
	// store.ListDevices 已经是一个 func(*gin.Context) 类型的值，
	// 直接当 gin.HandlerFunc 用 —— 阶段 3「函数是一等公民」的应用
	//
	// 花括号 {} 只是为了让缩进清晰，没有语法作用
	// ===========================================================
	api := r.Group("/api")
	{
		api.GET("/devices", store.ListDevices)                      // 列表 + 搜索 + 分页
		api.GET("/devices/:id", store.GetDevice)                    // 查单条
		api.POST("/devices", store.CreateDevice)                    // 新增
		api.PATCH("/devices/:id", store.UpdateDevice)               // 部分更新
		api.DELETE("/devices/:id", store.DeleteDevice)              // 单条删除
		api.POST("/devices/batch-delete", store.BatchDeleteDevices) // 批量删除
	}

	// 启动信息：出问题时能立刻确认「工作目录对不对」
	wd, _ := os.Getwd()
	fmt.Println("前端页面: http://localhost:8080/")
	fmt.Println("接口前缀: http://localhost:8080/api/devices")
	fmt.Println("工作目录:", wd, "（web/index.html 必须在这里）")

	// ===========================================================
	// ⑦ 启动
	//
	// r.Run 是阻塞的：它会一直监听，直到进程被杀或出错
	// 接住返回值：端口被占用时能立刻看到 "listen tcp :8080: bind: ..."
	// 不接的话进程静默退出，你只会看到 curl 连不上，查不出原因
	// ===========================================================
	if err := r.Run(":8080"); err != nil {
		log.Fatal("启动失败: ", err)
	}
}

// ---------------------------------------------------------------
// requestID 给每个请求生成唯一 ID
//
// 作用：一次请求可能在多个中间件/handler 里打日志，
//
//	有了 ID 就能把散落的日志串成一条线（生产排障必备）
//
// 这里用纳秒时间戳（够用且零依赖），正式项目通常用 UUID
// ---------------------------------------------------------------
func requestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := fmt.Sprintf("%d", time.Now().UnixNano())
		c.Set("requestID", id)       // 存进上下文，后续 handler 可以取
		c.Header("X-Request-ID", id) // 返回给客户端，出问题时让用户报这个号
		c.Next()                     // 放行给后续中间件和 handler
	}
}

// ---------------------------------------------------------------
// accessLog 记录每个请求的访问日志
//
// c.Next() 之前的代码在 handler 执行【前】运行
// c.Next() 之后的代码在 handler 执行【完】运行
// 所以这里能拿到最终的状态码和总耗时
// ---------------------------------------------------------------
func accessLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next() // 等后续所有 handler 执行完

		log.Printf("[%s] %s %s %d %v",
			c.GetString("requestID"),                  // 请求 ID
			c.Request.Method,                          // GET / POST ...
			c.Request.URL.Path,                        // /api/devices
			c.Writer.Status(),                         // 实际返回的状态码
			time.Since(start).Round(time.Microsecond), // 耗时
		)
	}
}

// PS F:\MY\study\go\code\15-gin-crud> go run .
// [GIN-debug] [WARNING] Running in "debug" mode. Switch to "release" mode in production.
//  - using env:   export GIN_MODE=release
//  - using code:  gin.SetMode(gin.ReleaseMode)

// [GIN-debug] GET    /                         --> github.com/gin-gonic/gin.(*RouterGroup).StaticFile.func1 (4 handlers)
// [GIN-debug] HEAD   /                         --> github.com/gin-gonic/gin.(*RouterGroup).StaticFile.func1 (4 handlers)
// [GIN-debug] GET    /api/devices              --> main.(*Store).ListDevices-fm (4 handlers)
// [GIN-debug] GET    /api/devices/:id          --> main.(*Store).GetDevice-fm (4 handlers)
// [GIN-debug] POST   /api/devices              --> main.(*Store).CreateDevice-fm (4 handlers)
// [GIN-debug] PATCH  /api/devices/:id          --> main.(*Store).UpdateDevice-fm (4 handlers)
// [GIN-debug] DELETE /api/devices/:id          --> main.(*Store).DeleteDevice-fm (4 handlers)
// [GIN-debug] POST   /api/devices/batch-delete --> main.(*Store).BatchDeleteDevices-fm (4 handlers)
// 前端页面: http://localhost:8080/
// 接口前缀: http://localhost:8080/api/devices
// 工作目录: F:\MY\study\go\code\15-gin-crud （web/index.html 必须在这里）
// [GIN-debug] [WARNING] You trusted all proxies, this is NOT safe. We recommend you to set a value.
// Please check https://github.com/gin-gonic/gin/blob/master/docs/doc.md#dont-trust-all-proxies for details.
// [GIN-debug] Listening and serving HTTP on :8080

/* ===== 验收评价（2026-12-15）=====
【定位】装配层。只做四件事：连库、建表、装配 Store、启动。零业务逻辑。

【覆盖度】路由 6 条全部注册成功（见上方运行日志），前端页面挂在 "/"。

【亮点】
- TranslateError: true 让唯一冲突能被 errors.Is(gorm.ErrDuplicatedKey) 精确捕获
- AutoMigrate 的返回值有检查，建表失败立刻退出而不是等到第一次查询才炸
- gin.New() + 手动装 Recovery，比 gin.Default() 更清楚装了哪些中间件
- StaticFile("/") 而非 Static("/")，避开 /*filepath 与 /api 路由冲突
- requestID 中间件把 ID 同时写进 Context 和响应头，前后端都能追溯
- accessLog 把 c.Next() 夹在中间，拿到的是最终状态码和总耗时
- r.Run 返回值用 log.Fatal 接住，端口占用时能立刻看到原因

【待改进】
1. 缺 .gitignore：dev.db 和 *.exe 会跟着提交，建议在 go/ 下加两条忽略规则
2. 没有优雅关闭：生产环境应监听 SIGTERM，用 srv.Shutdown(ctx) 让在途请求跑完
3. 端口 8080 硬编码，生产应从环境变量或配置文件读取
4. 缺 CORS 中间件：前端如果独立部署（非同源）会直接被浏览器拦掉
===== 验收评价结束 ===== */
