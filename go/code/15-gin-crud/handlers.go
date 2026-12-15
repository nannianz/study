package main

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ===============================================================
// 一、统一响应格式
//
// 所有接口都返回同一形状，前端只需写一次处理逻辑：
//   成功：{"code": 0, "data": ...}
//   失败：{"code": 40001, "message": "id 不合法"}
//
// 为什么不用纯 HTTP 状态码表达一切：
//   HTTP 只有几十个状态码，业务错误种类远多于它
//   code 字段让你能细分（40001 id 非法 / 40002 参数缺失）
// ===============================================================

// ok 成功响应：HTTP 200 + code 0
func ok(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": data})
}

// created 创建成功：HTTP 201 + 回填后的对象（前端能直接拿到 id）
func created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": data})
}

// fail 失败响应：HTTP 状态码 + 业务码 + 人类可读信息
func fail(c *gin.Context, status int, code int, msg string) {
	c.JSON(status, gin.H{"code": code, "message": msg})
}

// ===============================================================
// 二、请求体结构（DTO，Data Transfer Object）
//
// 为什么不直接用 Device：
//   1. 防止客户端伪造 id / created_at（这些应该由服务端生成）
//   2. binding tag 校验规则集中在这里，一眼看清接口约束
// ===============================================================

// CreateReq 新增设备的入参
type CreateReq struct {
	// required：空字符串会被拦下，自动返回 400
	Name string `json:"name" binding:"required"`
	// min=0：负数被拦下，允许 0
	Price float64 `json:"price" binding:"min=0"`
}

// UpdateReq 部分更新的入参
//
// 全部用指针：nil 表示「客户端没传这个字段」，不更新它
// 如果用 float64，收到 0 就分不清是「要改成 0」还是「没传」
type UpdateReq struct {
	Name  *string  `json:"name"`
	Price *float64 `json:"price" binding:"omitempty,min=0"`
}

// BatchDeleteReq 批量删除的入参
type BatchDeleteReq struct {
	// required：字段必须存在；min=1：数组长度至少 1
	IDs []uint `json:"ids" binding:"required,min=1"`
}

// ===============================================================
// 三、工具函数
// ===============================================================

// parseID 解析路径参数 :id
//
// 返回 (id, true) 表示解析成功；(0, false) 表示失败
// 失败时已经写好了响应，调用方直接 return 即可
//
// 为什么不直接 strconv.Atoi 然后忽略错误：
//
//	/devices/abc 会让 Atoi 返回 0，之后的查询会变成 WHERE id = 0，
//	看起来「没数据」，实际是参数错了——必须显式区分这两种情况
func parseID(c *gin.Context) (uint, bool) {
	v, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || v == 0 {
		fail(c, http.StatusBadRequest, 40001, "id 不合法")
		return 0, false
	}
	return uint(v), true
}

// isDuplicate 判断是否是唯一索引冲突
//
// 两条路都要走：
//  1. gorm.Config 里开了 TranslateError，驱动原始错误会被翻译成
//     gorm.ErrDuplicatedKey，用 errors.Is 精确匹配
//  2. 兜底：没开 TranslateError 时，靠错误文本里的 "UNIQUE" 关键字
func isDuplicate(err error) bool {
	return errors.Is(err, gorm.ErrDuplicatedKey) ||
		strings.Contains(err.Error(), "UNIQUE")
}

// ===============================================================
// 四、Handlers
//
// 全部挂成 *Store 的方法：既能直接调 s.List / s.Create，
// 又能让 main.go 里 store.ListDevices 直接当 gin.HandlerFunc 用
// ===============================================================

// ListDevices GET /api/devices?q=&page=1&size=10
//
// 流程：读参数 → 调 storage → 包响应
// handler 里不出现任何 gorm 代码，这是分层的红线
func (s *Store) ListDevices(c *gin.Context) {
	// DefaultQuery：参数不存在时用默认值，省掉判空
	// Atoi 失败返回 0，storage 里会兜底成 1，不用在这里报错
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	q := strings.TrimSpace(c.Query("q")) // Query：纯读取，不存在返回空串

	// 传指针是因为 storage 内部会修正非法的 page/size
	// 修正后的值要读回来告诉前端「实际用的是第几页、每页几条」
	query := ListQuery{Q: q, Page: page, Size: size}
	list, total, err := s.List(&query)
	if err != nil {
		fail(c, http.StatusInternalServerError, 50001, "查询失败: "+err.Error())
		return
	}

	// 返回分页元信息，前端用它渲染「第 1/3 页，共 25 条」
	ok(c, gin.H{
		"list":  list,
		"total": total,
		"page":  query.Page, // 用修正后的值，不是原始的 page
		"size":  query.Size,
	})
}

// GetDevice GET /api/devices/:id
func (s *Store) GetDevice(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return // 响应已经在 parseID 里写好了
	}

	d, err := s.GetByID(id)
	if err != nil {
		// 关键：区分「没这条数据」和「数据库出故障」
		// 前者返回 404，后者返回 500 —— 前端处理逻辑完全不同
		if errors.Is(err, gorm.ErrRecordNotFound) {
			fail(c, http.StatusNotFound, 40401, "设备不存在")
			return
		}
		fail(c, http.StatusInternalServerError, 50002, "查询失败: "+err.Error())
		return
	}
	ok(c, d)
}

// CreateDevice POST /api/devices
func (s *Store) CreateDevice(c *gin.Context) {
	// 用 ShouldBindJSON 而不是 BindJSON：
	//   BindJSON：校验失败自动写 400 + 空 body，你无法自定义响应
	//   ShouldBindJSON：只返回 error，响应怎么写给调用方决定
	var req CreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, 40002, err.Error())
		return
	}

	// binding:"required" 能拦住空字符串，但拦不住 "   "（全是空格）
	// 所以 trim 之后还要再判一次
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		fail(c, http.StatusBadRequest, 40002, "设备名不能为空")
		return
	}

	// 只把需要的字段搬进 Device，ID 和 CreatedAt 交给数据库生成
	d := Device{Name: req.Name, Price: req.Price}
	if err := s.Create(&d); err != nil {
		if isDuplicate(err) {
			fail(c, http.StatusConflict, 40901, "设备名已存在")
			return
		}
		fail(c, http.StatusInternalServerError, 50003, "创建失败: "+err.Error())
		return
	}

	// 返回的 d 已经带上了回填的 ID 和 CreatedAt，前端可直接用
	created(c, d)
}

// UpdateDevice PATCH /api/devices/:id
//
// PATCH = 部分更新：只改传了的字段
// PUT   = 全量替换：没传的字段会被重置成零值
func (s *Store) UpdateDevice(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return
	}

	var req UpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, 40002, err.Error())
		return
	}

	// 只把「非 nil」的字段放进 map
	// 这是 PATCH 语义的核心：没传的字段根本不出现在 UPDATE 语句里
	fields := map[string]any{}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name) // 指针要解引用才能拿到值
		if name == "" {
			fail(c, http.StatusBadRequest, 40002, "设备名不能为空")
			return
		}
		fields["name"] = name
	}
	if req.Price != nil {
		fields["price"] = *req.Price
	}

	// 一个字段都没传 = 空请求，直接拒绝
	if len(fields) == 0 {
		fail(c, http.StatusBadRequest, 40003, "没有要更新的字段")
		return
	}

	affected, err := s.Update(id, fields)
	if err != nil {
		if isDuplicate(err) {
			fail(c, http.StatusConflict, 40901, "设备名已存在")
			return
		}
		fail(c, http.StatusInternalServerError, 50004, "更新失败: "+err.Error())
		return
	}

	// RowsAffected 为 0：id 不存在，SQL 没匹配到任何行
	if affected == 0 {
		fail(c, http.StatusNotFound, 40401, "设备不存在")
		return
	}

	// 再查一次返回最新数据，让前端拿到改完的完整对象
	d, err := s.GetByID(id)
	if err != nil {
		fail(c, http.StatusInternalServerError, 50002, "查询失败: "+err.Error())
		return
	}
	ok(c, d)
}

// DeleteDevice DELETE /api/devices/:id
func (s *Store) DeleteDevice(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return
	}

	affected, err := s.Delete(id)
	if err != nil {
		fail(c, http.StatusInternalServerError, 50005, "删除失败: "+err.Error())
		return
	}
	if affected == 0 {
		fail(c, http.StatusNotFound, 40401, "设备不存在")
		return
	}
	ok(c, gin.H{"deleted": affected})
}

// BatchDeleteDevices POST /api/devices/batch-delete
//
// 为什么用 POST 不用 DELETE：
//
//	DELETE 带请求体在很多代理/客户端会被丢弃
//	POST + body 是最稳的批量删除姿势
func (s *Store) BatchDeleteDevices(c *gin.Context) {
	var req BatchDeleteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, 40002, "ids 不能为空")
		return
	}

	// 上限保护：防止一次删掉几十万条把数据库锁死
	if len(req.IDs) > 100 {
		fail(c, http.StatusBadRequest, 40004, "一次最多删除 100 条")
		return
	}

	affected, err := s.BatchDelete(req.IDs)
	if err != nil {
		fail(c, http.StatusInternalServerError, 50005, "批量删除失败: "+err.Error())
		return
	}
	ok(c, gin.H{"deleted": affected})
}

/* ===== 验收评价（2026-12-15）=====
【定位】HTTP 层。只做「翻译」：解参数 → 调 storage → 写 JSON，不出现任何 gorm 调用。

【覆盖度】6 个 handler 齐全，与 main.go 的路由一一对应。

【亮点】
- ok / created / fail 三件套统一响应，前端只需写一次解析逻辑
- CreateReq 与 Device 分离（DTO 模式），客户端无法伪造 id / created_at
- UpdateReq 全指针字段：nil = 没传，分得清「改成 0」和「不修改」
- RowsAffected == 0 判 404，没有把「SQL 成功但没匹配」当成功
- isDuplicate 双保险：ErrDuplicatedKey + 文本兜底，唯一冲突返回 409 而非 500
- 用 ShouldBindJSON 而非 BindJSON，校验失败能带具体原因给前端
- parseID 把「参数非法」和「数据不存在」分成 400 / 404 两种语义

【待改进】
1. 500 类错误把 err.Error() 原样返回前端，会泄露 SQL 细节、表名、字段名
   生产环境应打日志 + 返回通用文案
2. UpdateDevice 改完后 s.GetByID 若因并发删除失败，返回的是 500 而非 404
   概率极低，严格做法是再判一次 ErrRecordNotFound
3. 缺 context：c.Request.Context() 没有透传到 storage，失去超时与取消能力
===== 验收评价结束 ===== */
