package main

import (
	"fmt"

	"go.uber.org/fx"
)

type Config struct{ DSN string }
type DB struct{ DSN string }
type Repo struct{ db *DB }
type Service struct{ repo *Repo }

func NewConfig() *Config {
	fmt.Println("[1] 构造 Config")
	return &Config{DSN: "dev.db"}
}

func NewDB(c *Config) *DB {
	fmt.Println("[2] 构造 DB，读到 Config.DSN =", c.DSN)
	return &DB{DSN: c.DSN}
}

// func NewDB(c *Config, r *Repo) *DB {
// 	fmt.Println("[2] 构造 DB，读到 Config.DSN =", c.DSN)
// 	return &DB{DSN: c.DSN}
// }

func NewRepo(db *DB) *Repo {
	fmt.Println("[3] 构造 Repo，读到 DB.DSN =", db.DSN)
	return &Repo{db: db}
}

func NewService(r *Repo) *Service {
	fmt.Println("[4] 构造 Service")
	return &Service{repo: r}
}

var PGModule = fx.Module("pgsql",
	fx.Provide(NewDB, NewRepo),
)

var ServiceModule = fx.Module("service",
	fx.Provide(NewConfig, NewService),
)

// fx.In：告诉 fx「这个 struct 的字段请自动注入」
// 字段必须首字母大写；名字随便叫，fx 只看类型 *Service
type Params struct {
	fx.In
	Svc *Service
}

func main() {
	fmt.Println("=== 开始装配 ===")
	app := fx.New(
		PGModule,
		ServiceModule,
		fx.Invoke(func(p Params) {
			fmt.Println("[5] Invoke：Service 已就绪，p.Svc =", p.Svc)
		}),
	)
	// app := fx.New(
	// 	fx.Provide(NewConfig, NewDB, NewRepo, NewService),
	// 	fx.Invoke(func(s *Service) {
	// 		fmt.Println("[5] Invoke：Service 已就绪")
	// 	}),
	// )

	if err := app.Err(); err != nil {
		fmt.Println("启动失败:", err)
		return
	}
	fmt.Println("=== 装配完成 ===")
}

// PS F:\MY\study\go\code\16-fx> go run .
// === 开始装配 ===
// [Fx] PROVIDE    fx.Lifecycle <= go.uber.org/fx.New.func1()
// [Fx] PROVIDE    fx.Shutdowner <= go.uber.org/fx.(*App).shutdowner-fm()
// [Fx] PROVIDE    fx.DotGraph <= go.uber.org/fx.(*App).dotGraph-fm()
// [Fx] PROVIDE    *main.Config <= main.NewConfig()
// [Fx] PROVIDE    *main.DB <= main.NewDB()
// [Fx] PROVIDE    *main.Repo <= main.NewRepo()
// [Fx] PROVIDE    *main.Service <= main.NewService()
// [Fx] INVOKE             main.main.func1()
// [Fx] BEFORE RUN provide: main.NewConfig()
// [1] 构造 Config
// [Fx] RUN        provide: main.NewConfig() in 0s
// [Fx] BEFORE RUN provide: main.NewDB()
// [2] 构造 DB，读到 Config.DSN = dev.db
// [Fx] RUN        provide: main.NewDB() in 0s
// [Fx] BEFORE RUN provide: main.NewRepo()
// [3] 构造 Repo，读到 DB.DSN = dev.db
// [Fx] RUN        provide: main.NewRepo() in 0s
// [Fx] BEFORE RUN provide: main.NewService()
// [4] 构造 Service
// [Fx] RUN        provide: main.NewService() in 0s
// [5] Invoke：Service 已就绪
// === 装配完成 ===

//删除repo
// PS F:\MY\study\go\code\16-fx> go run .
// === 开始装配 ===
// [Fx] PROVIDE    fx.Lifecycle <= go.uber.org/fx.New.func1()
// [Fx] PROVIDE    fx.Shutdowner <= go.uber.org/fx.(*App).shutdowner-fm()
// [Fx] PROVIDE    fx.DotGraph <= go.uber.org/fx.(*App).dotGraph-fm()
// [Fx] PROVIDE    *main.Config <= main.NewConfig()
// [Fx] PROVIDE    *main.DB <= main.NewDB()
// [Fx] PROVIDE    *main.Service <= main.NewService()
// [Fx] INVOKE             main.main.func1()
// [Fx] ERROR              fx.Invoke(main.main.func1()) called from:
// main.main
//         F:/MY/study/go/code/16-fx/main.go:39
// runtime.main
//         C:/Program Files/Go/src/runtime/proc.go:302
// Failed: could not build arguments for function "main".main.func1
//         F:/MY/study/go/code/16-fx/main.go:39:
// failed to build *main.Service:
// missing dependencies for function "main".NewService
//         F:/MY/study/go/code/16-fx/main.go:29:
// missing type:
//         - *main.Repo (did you mean to Provide it?)
// 启动失败: could not build arguments for function "main".main.func1 (F:/MY/study/go/code/16-fx/main.go:39): failed to build *main.Service: missing dependencies for function "main".NewService (F:/MY/study/go/code/16-fx/main.go:29): missing type: *main.Repo
// PS F:\MY\study\go\code\16-fx>

//改 NewDB 让它依赖 *Repo：func NewDB(c *Config, r *Repo) *DB，再 go run .：
// PS F:\MY\study\go\code\16-fx> go run .
// === 开始装配 ===
// [Fx] PROVIDE    fx.Lifecycle <= go.uber.org/fx.New.func1()
// [Fx] PROVIDE    fx.Shutdowner <= go.uber.org/fx.(*App).shutdowner-fm()
// [Fx] PROVIDE    fx.DotGraph <= go.uber.org/fx.(*App).dotGraph-fm()
// [Fx] PROVIDE    *main.Config <= main.NewConfig()
// [Fx] PROVIDE    *main.DB <= main.NewDB()
// [Fx] PROVIDE    *main.Repo <= main.NewRepo()
// [Fx] PROVIDE    *main.Service <= main.NewService()
// [Fx] INVOKE             main.main.func1()
// [Fx] ERROR              fx.Invoke(main.main.func1()) called from:
// main.main
//         F:/MY/study/go/code/16-fx/main.go:43
// runtime.main
//         C:/Program Files/Go/src/runtime/proc.go:302
// Failed: cycle detected in dependency graph:
// func(*main.Config, *main.Repo) *main.DB provided by "main".NewDB (F:/MY/study/go/code/16-fx/main.go:23)
//         depends on func(*main.DB) *main.Repo provided by "main".NewRepo (F:/MY/study/go/code/16-fx/main.go:28)
//         depends on func(*main.Config, *main.Repo) *main.DB provided by "main".NewDB (F:/MY/study/go/code/16-fx/main.go:23)
// 启动失败: cycle detected in dependency graph: func(*main.Config, *main.Repo) *main.DB provided by "main".NewDB (F:/MY/study/go/code/16-fx/main.go:23)
//         depends on func(*main.DB) *main.Repo provided by "main".NewRepo (F:/MY/study/go/code/16-fx/main.go:28)
//         depends on func(*main.Config, *main.Repo) *main.DB provided by "main".NewDB (F:/MY/study/go/code/16-fx/main.go:23)
// PS F:\MY\study\go\code\16-fx>

//第四步
// PS F:\MY\study\go\code\16-fx> go run .
// === 开始装配 ===
// [Fx] PROVIDE    fx.Lifecycle <= go.uber.org/fx.New.func1()
// [Fx] PROVIDE    fx.Shutdowner <= go.uber.org/fx.(*App).shutdowner-fm()
// [Fx] PROVIDE    fx.DotGraph <= go.uber.org/fx.(*App).dotGraph-fm()
// [Fx] PROVIDE    *main.DB <= main.NewDB() from module "pgsql"
// [Fx] PROVIDE    *main.Repo <= main.NewRepo() from module "pgsql"
// [Fx] PROVIDE    *main.Config <= main.NewConfig() from module "service"
// [Fx] PROVIDE    *main.Service <= main.NewService() from module "service"
// [Fx] INVOKE             main.main.func1()
// [Fx] BEFORE RUN provide: main.NewConfig() from module "service"
// [1] 构造 Config
// [Fx] RUN        provide: main.NewConfig() in 0s from module "service"
// [Fx] BEFORE RUN provide: main.NewDB() from module "pgsql"
// [2] 构造 DB，读到 Config.DSN = dev.db
// [Fx] RUN        provide: main.NewDB() in 0s from module "pgsql"
// [Fx] BEFORE RUN provide: main.NewRepo() from module "pgsql"
// [3] 构造 Repo，读到 DB.DSN = dev.db
// [Fx] RUN        provide: main.NewRepo() in 0s from module "pgsql"
// [Fx] BEFORE RUN provide: main.NewService() from module "service"
// [4] 构造 Service
// [Fx] RUN        provide: main.NewService() in 518.1µs from module "service"
// [5] Invoke：Service 已就绪
// === 装配完成 ===

//5
// PS F:\MY\study\go\code\16-fx> go run .
// === 开始装配 ===
// [Fx] PROVIDE    fx.Lifecycle <= go.uber.org/fx.New.func1()
// [Fx] PROVIDE    fx.Shutdowner <= go.uber.org/fx.(*App).shutdowner-fm()
// [Fx] PROVIDE    fx.DotGraph <= go.uber.org/fx.(*App).dotGraph-fm()
// [Fx] PROVIDE    *main.DB <= main.NewDB() from module "pgsql"
// [Fx] PROVIDE    *main.Repo <= main.NewRepo() from module "pgsql"
// [Fx] PROVIDE    *main.Config <= main.NewConfig() from module "service"
// [Fx] PROVIDE    *main.Service <= main.NewService() from module "service"
// [Fx] INVOKE             main.main.func1()
// [Fx] BEFORE RUN provide: main.NewConfig() from module "service"
// [1] 构造 Config
// [Fx] RUN        provide: main.NewConfig() in 0s from module "service"
// [Fx] BEFORE RUN provide: main.NewDB() from module "pgsql"
// [2] 构造 DB，读到 Config.DSN = dev.db
// [Fx] RUN        provide: main.NewDB() in 0s from module "pgsql"
// [Fx] BEFORE RUN provide: main.NewRepo() from module "pgsql"
// [3] 构造 Repo，读到 DB.DSN = dev.db
// [Fx] RUN        provide: main.NewRepo() in 0s from module "pgsql"
// [Fx] BEFORE RUN provide: main.NewService() from module "service"
// [4] 构造 Service
// [Fx] RUN        provide: main.NewService() in 14.4µs from module "service"
// [5] Invoke：Service 已就绪，p.Svc = &{0x27d7f6d2c270}
// === 装配完成 ===
// PS F:\MY\study\go\code\16-fx>

// ===== 思考题自答（2026-12-22）=====
// ① 如果两个构造函数都返回 *DB（比如再加一个 NewDB2 一起 fx.Provide），fx 会怎样？
//    原答：会报错，因为 NewDB2 依赖 NewDB，而 NewDB 依赖 NewRepo，导致循环依赖
//    修正：不是循环依赖。fx 启动时直接报「同一类型被提供了两次」的冲突：
//          cannot provide *main.DB from "main".NewDB2 (...) already provided by "main".NewDB (...)
//          容器以「类型」为唯一 key，一个 key 只能有一个提供者。想同类型放两份，得用 fx.Annotate + fx.ResultTags(`name:"db2"`) 起别名，或用 fx.Out 分组。
// ② 为什么 fx.Provide 传的是函数而不是函数的返回值？写成 fx.Provide(NewDB()) 会怎样？
//    原答：会报错，因为 NewDB 是一个函数，而不是一个值
//    修正：方向说反了——fx.Provide 要的正是「构造函数」：容器只看签名，等 Invoke 需要 *DB 时才调用它，并把参数 *Config 自动解析后传进去，这才叫依赖注入。
//          写 fx.Provide(NewDB())：先求值再传参，而 NewDB 缺 *Config 实参 → 编译期直接报 not enough arguments in call to NewDB。
//          换成无参构造器（如 fx.Provide(NewConfig())）能编译（Provide 参数是 ...interface{}），但 fx 运行时会报 must provide constructor function, got &{dev.db} (type *main.Config)。
//          想直接提供现成的值，用 fx.Supply(x)，那是另一套 API。

/* ===== 验收评价（2026-12-22）=====
【定位】阶段 7 第一课 · uber/fx 依赖注入动手练习（code/16-fx）。
【覆盖度】5 步全部走通并留档：
  1) 最小可跑版：Config → DB → Repo → Service 四层自动装配，[1]~[5] 顺序正确
  2) 删 NewRepo 的 Provide → missing type: *main.Repo（启动期拦截）
  3) NewDB 加 r *Repo → cycle detected in dependency graph（环被容器拦住）
  4) 官方 Module 打包 → 日志出现 from module "pgsql" / "service"
  5) fx.In 参数对象 Params{Svc *Service} → Invoke 打印 p.Svc = &{0x...}（非 nil，注入成功）
  go.mod 里 go.uber.org/fx 已由 indirect 转为直接依赖（go mod tidy 已生效）。

【亮点】
- 每步的失败输出都原样贴进文件注释，而不是只留成功那份——缺依赖 / 依赖环 / Module 归组的证据链完整
- 第 4 步踩到「Invoke 里照抄注释占位」的坑并自行定位（[4] 有、[5] 无），理解了 Invoke 才是「真正要执行的入口」
- 第 5 步把 Params 定义在 main 之前（包级），字段 Svc 首字母大写、类型 *Service，与 smb 的 StartupParams 写法一致
- 能说出 Params 打印成 &{0x...} 是指针值不是 nil

【问题与建议】
1. 思考题①答偏（说成循环依赖）→ 正确答案是「同类型重复提供，fx 报 already provided by」；容器按类型做 key。
2. 思考题②方向说反 → fx.Provide 收的就是构造函数（延迟调用 + 自动注入参数）；NewDB() 是先求值，编译期就报缺参。
3. 文件末尾思考题那两行题干之前漏写 //，会破坏编译——已在本块上方补成注释（只加注释，未动代码）。
4. 遗留（可选）：main.go 里还留着注释掉的旧版 NewDB 和旧 fx.New，验收后可删；另可试 fx.Supply / fx.Annotate 加深理解。

【思考题补全】
① 两个构造函数都返回 *DB → 启动报错：cannot provide *main.DB from "main".NewDB2 ... already provided by "main".NewDB ...；同类型多实例要 fx.Annotate + fx.ResultTags(`name:"db2"`) 或 fx.Out 分组。
② Provide 传函数 = 声明「怎么造」而非「已造好」：容器按需调用、参数自动注入；fx.Provide(NewDB()) 编译期报 not enough arguments in call to NewDB；无参构造器写成 fx.Provide(NewConfig()) 则运行时报 must provide constructor function, got ...；传现成值用 fx.Supply。
===== 验收评价结束 ===== */

