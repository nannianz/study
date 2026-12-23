package main

import (
	"context"
	"fmt"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// 两个实体：Store[T] 要同时服务它们
type Device struct {
	ID    uint `gorm:"primaryKey"`
	Name  string
	Price float64
}

type Site struct {
	ID     uint `gorm:"primaryKey"`
	Name   string
	Region string
}

// 泛型仓储：db 是共享的，T 决定表名和数据类型
type Store[T any] struct {
	db *gorm.DB
}

func NewStore[T any](db *gorm.DB) *Store[T] {
	return &Store[T]{db: db}
}

func (s *Store[T]) Insert(ctx context.Context, obj *T) error {
	return s.db.WithContext(ctx).Create(obj).Error
}

func (s *Store[T]) DeleteById(ctx context.Context, obj *T) error {
	return s.db.WithContext(ctx).Delete(obj).Error
}

func (s *Store[T]) UpdateById(ctx context.Context, obj *T, fields []string) error {
	return s.db.WithContext(ctx).Model(obj).Select(fields).Updates(obj).Error
}

func (s *Store[T]) FindByWhere(ctx context.Context, where string, args ...interface{}) ([]*T, error) {
	tmp := make([]*T, 0)
	err := s.db.WithContext(ctx).Where(where, args...).Find(&tmp).Error
	return tmp, err
}

func main() {
	ctx := context.Background()

	db, err := gorm.Open(sqlite.Open("dev.db"), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	if err := db.AutoMigrate(&Device{}, &Site{}); err != nil {
		panic(err)
	}

	devStore := NewStore[Device](db) // 此刻 T = Device
	siteStore := NewStore[Site](db)  // 此刻 T = Site

	dev := &Device{Name: "AP1", Price: 100}
	if err := devStore.Insert(ctx, dev); err != nil {
		panic(err)
	}
	fmt.Println("插入 Device：", dev)

	site := &Site{Name: "北京机房", Region: "华北"}
	if err := siteStore.Insert(ctx, site); err != nil {
		panic(err)
	}
	fmt.Println("插入 Site：", site)

	devs, err := devStore.FindByWhere(ctx, "name = ?", "AP1")
	if err != nil {
		panic(err)
	}
	fmt.Println("查 Device(name=AP1)：", len(devs), "条", devs[0].Name, devs[0].Price)

	sites, err := siteStore.FindByWhere(ctx, "region = ?", "华北")
	if err != nil {
		panic(err)
	}
	fmt.Println("查 Site(region=华北)：", len(sites), "条", sites[0].Name, sites[0].Region)

	// 验证白名单：改了两个字段，只允许 price 落库
	dev.Name = "不该被改的名字"
	dev.Price = 199.9
	if err := devStore.UpdateById(ctx, dev, []string{"price"}); err != nil {
		panic(err)
	}
	check, err := devStore.FindByWhere(ctx, "id = ?", dev.ID)
	if err != nil {
		panic(err)
	}
	fmt.Println("UpdateById 后：", check[0].Name, check[0].Price)

	// 顺带验 DeleteById（obj 必须带主键）
	if err := siteStore.DeleteById(ctx, site); err != nil {
		panic(err)
	}
	left, err := siteStore.FindByWhere(ctx, "id = ?", site.ID)
	if err != nil {
		panic(err)
	}
	fmt.Println("DeleteById 后查到：", len(left), "条")
}

// PS F:\MY\study\go\code\16-repo> go run .
// 插入 Device： &{1 AP1 100}
// 插入 Site： &{1 北京机房 华北}
// 查 Device(name=AP1)： 1 条 AP1 100
// 查 Site(region=华北)： 1 条 北京机房 华北
// UpdateById 后： AP1 199.9
// DeleteById 后查到： 0 条
// PS F:\MY\study\go\code\16-repo>

// ===== 思考题自答（2026-12-22）=====
// ① UpdateById 时忘了给 obj 主键（ID 还是 0），gorm 会怎么做？为什么是好事？
//    原答：gorm 会报错，因为没有主键，无法更新哪条记录。
//    修正：方向对，补全细节——报的是 gorm 的 WHERE conditions required（ErrMissingWhereClause）。
//          这是 gorm 的保护机制：默认禁止无 WHERE 条件的全表 Update/Delete，避免一条语句把整张表改掉
//          （真要全局更新得显式 AllowGlobalUpdate）。
// ② DeleteById(ctx, obj) 传只填了 ID、其他字段为空的 obj 可以吗？为什么？
//    原答：可以，但是没有其他字段，无法删除哪条记录。
//    修正：前半对、后半说反了。只填 ID 恰恰是标准用法——gorm 按主键生成 DELETE FROM sites WHERE id = ?，
//          其余字段根本不进 SQL，空不空无所谓。
// ③ 加一个 FindById(ctx, obj *T)，核心一行写什么？和 FindByWhere 有什么区别？
//    原答：FindById 只查一条，FindByWhere 可以查多条。
//    修正：核心一行是 return s.db.WithContext(ctx).First(obj).Error。
//          区别不只是条数：First 查不到返回 gorm.ErrRecordNotFound，且结果回填进传入的 obj（obj 既是条件又是结果容器）；
//          FindByWhere 返回 []*T，查不到是空切片，不报错。

/* ===== 验收评价（2026-12-22）=====
【定位】阶段 7 第二课 · 泛型仓储动手练习（code/16-repo/main.go）。
【覆盖度】任务清单 5/5 全过：
  1) 独立目录 + go.mod + gorm / glebarez-sqlite 依赖就绪（纯 Go 驱动，CGO_ENABLED=0 可编译）
  2) Store[T any] + NewStore[T any](db) 到位
  3) 4 个方法齐全：Insert / DeleteById / UpdateById / FindByWhere，全部 WithContext(ctx)
  4) Device + Site 两个实体共用同一套 Store[T]：AutoMigrate → 各插一条 → 各查一条
  5) 白名单验证通过：故意改 Name+Price，只传 []string{"price"} → 输出「UpdateById 后： AP1 199.9」，Name 没变
  额外：主动验证了 DeleteById（删 Site 后再查 0 条）；运行输出 6 行与讲义预期一致（留档 112-119 行）；
  go vet 通过，go.mod 依赖分组干净。

【亮点】
- 4 个方法核心行与 gobase postgresql.go 一一对应（Create / Delete / Model.Select.Updates / Where.Find），且都加了 WithContext(ctx)，提前对齐真实工程的 ctx 习惯
- devStore / siteStore 两个实例演示「一份代码服务两个实体」，T 在 NewStore[X](db) 那刻确定
- 白名单验证做了对照实验：改两个字段、只放行一个、再查库——用输出当证据，而不是只看代码
- 任务没强制要求验证删除，仍把 DeleteById 跑了一遍

【问题与建议】
1. 思考题①缺「为什么是好事」：报错原文是 WHERE conditions required（ErrMissingWhereClause），意义是默认禁止无 WHERE 的全表写操作。
2. 思考题②后半答反：只填 ID 的 obj 是标准写法，Delete 只认主键，其他字段不参与 SQL。
3. 思考题③没写核心一行，区别也停在「条数」：First 结果回填 obj、查不到返回 ErrRecordNotFound；FindByWhere 返回 []*T、空结果是空切片不报错。
4. 提示：dev.db 留着无妨（go/.gitignore 已忽略 *.db），重跑前如需干净数据先删它。

【思考题补全】
① 缺主键 → gorm 报 WHERE conditions required；保护：默认拒绝无条件全表 Update/Delete（要放行得 AllowGlobalUpdate）。
② 可以，只填 ID 就够：DELETE FROM sites WHERE id = ?，其余字段不进 SQL。
③ func (s *Store[T]) FindById(ctx context.Context, obj *T) error { return s.db.WithContext(ctx).First(obj).Error }；
   区别：First 单条 + 回填 obj + 查不到 gorm.ErrRecordNotFound；FindByWhere 多条 → []*T，空结果空切片。
===== 验收评价结束 ===== */

// ===== 第三课思考题作答（2026-12-23，已按修正意见修改）=====
// ① 为什么 HTTP-over-MQTT 的请求/响应配对用 Redis 的 RPush/BLPop，而不是 Go 的 channel？单实例用 channel 行不行？
//    smb_server 多实例部署：发请求的协程（实例 A）和收到设备响应的 MQTT 订阅回调（实例 B）可能不在同一个进程；
//    Go channel 只能进程内通信，跨进程不行，所以要用共享存储 Redis。BLPop 以 SID 为 key 阻塞等结果，自带超时。
//    只部署一个实例可以：进程内用 map[SID]chan + 锁 + select 超时 就能配对，但多实例后必须换 Redis。
//
// ② EnableEnforce(false) 说明 smb_server 不做 HTTP 鉴权，为什么还持有 *casbin.Enforcer？两个用途：
//    1) 写策略：GrantResourceRole / RevokeResourceRole 调 AddNamedGroupingPolicy("g", userID, resourceID, role)
//       直接把 g 三元组写入 casbin_rule（EnableAutoSave(true)），并经 Redis watcher 通知其它实例 LoadPolicy()
//       —— 权限变更即时生效、不用重启服务；
//    2) 查角色：业务层读策略做判定/过滤——isPlatformStaff、getUserGlobalRoles 用
//       GetFilteredNamedGroupingPolicy("g2", 0, userID) 判断是否 platform_admin/platform_support；
//       siteservice.go:1631 用 ("g", 0, userID, mspDomainID) 取用户在某个 scope 下的直接角色。
//
// ③ 设备在 NAT 后面，改成「服务端直接 HTTP 调设备」卡在哪一步？MQTT 怎么绕过？
//    卡点不是鉴权，是网络可达性：设备在客户内网/NAT 后没有公网 IP，云端主动发起 TCP 连接时握手进不去
//    （NAT 只允许内网主动向外发起连接）。
//    MQTT 的做法：设备主动向外连 MQTT Broker（出站长连接），并订阅自己的 topic（http/request/<mac>）；
//    云端 publish 到 Broker，Broker 顺着这条已建立的长连接把消息推给设备；
//    设备收到后在本地执行自己的 HTTP 接口，再把响应 publish 回 http/response/<...>，请求带 SID 配对。
//    一句话：NAT 挡住「服务器 → 设备」的主动连接，MQTT 靠设备主动连出去、让消息走已经通的「设备 → Broker」通道反向送达。

// ===== 第四课思考题作答（2026-12-23，毕业精读 Site 更新全链路）=====
// ① 为什么更新接口用 PATCH + 全指针字段，而不是 PUT？remark 清空 JSON 怎么写？
//    PUT 语义是「全量替换」：没传的字段视为清空/置零，前端漏一个字段就会误清数据（局部表单/移动端不友好）。
//    PATCH 是「局部更新」：只改传了的字段。Go 用 *string 指针表达三态：
//      nil（字段没出现）= 不动库里的值；指向 "" / 空切片 = 显式清空；指向具体值 = 改成该值。
//    清空 remark 应写 {"remark": ""}；不能写 {"remark": null}（反序列化成 nil 指针，等同没传），
//    也不能省略（省略同样是 nil）。对照 stage6 的 15-gin-crud UpdateReq 也是全指针，同一思路。
//
// ② 异步副作用为什么用 context.Background() 而不是入参 ctx？直接用 ctx 会发生什么？
//    g.Request.Context() 随 HTTP handler 返回而被 net/http 取消；goroutine 在 handler 返回后才继续跑，
//    若传 ctx，里面的 DB / MQTT / 宽表调用会立刻拿到 context canceled 而失败（副作用静默丢失）。
//    后台任务要独立生命周期 → context.Background()；更稳妥是 WithTimeout 防 goroutine 泄漏。
//
// ③ UpdateById 的 fields 只传 ["updated_at"]（漏 name/tags）会怎样？为什么？
//    UpdateById = db.Model(obj).Select(fields).Updates(obj)：gorm 只把白名单列写进 SET，
//    其余列即使内存对象有值也被忽略。结果 SQL 只 SET updated_at ... WHERE site_id = ?，
//    库里 name/tags 保持旧值，接口却照样返回成功——静默不更新的 bug（仓储层不做业务校验）。
//    所以新增可更新字段必须同步三处：validate 校验 / 合并赋值 / fields append。
//
// ④ unbindSitesByACMAC 先清别站绑定，接着本站 UpdateById 失败，留下什么中间态？
//    prepareBindAC 内先把同一台 AC 从原站点解绑并落库（顺带清 acbaseinfo 归属），随后本站 UpdateById
//    出错 → 返回 ServerError；结果是原站点绑定被清、本站也没绑上，这台 AC 两边无归属，
//    且没有回滚/补偿（UpdateSite 未包事务，prepareBindAC 的改动已经生效）。
//    改进：整段放进 DB 事务（pgsql.StartTransaction + ctx 分支，第二课）失败 Rollback；
//    AC 归属/快照同步尽量同事务，或失败后写入补偿任务。
//
