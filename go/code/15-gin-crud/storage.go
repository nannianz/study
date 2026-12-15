package main

import (
	"strings"

	"gorm.io/gorm"
)

// Device 既是数据库模型，也是返回给前端的结构
// gorm tag 管建表，json tag 管 JSON 序列化
type Device struct {
	ID        uint    `gorm:"primaryKey" json:"id"`
	Name      string  `gorm:"type:varchar(64);uniqueIndex" json:"name"` // 唯一索引，名称不能重复
	Price     float64 `gorm:"default:0" json:"price"`
	CreatedAt int64   `gorm:"autoCreateTime:milli" json:"created_at"` // 插入时自动填毫秒时间戳
}

// Store 封装所有数据库操作
// db 小写 = 包内私有，外部只能通过方法访问，不能直接 store.db
type Store struct {
	db *gorm.DB // gorm 句柄（连接池 + 配置），多个 Store 可共享同一个
}

// NewStore 构造函数：把数据库句柄注入进来（依赖注入的雏形）
// 返回指针，因为所有方法都定义在 *Store 上
func NewStore(db *gorm.DB) *Store {
	return &Store{db: db}
}

// ListQuery 列表查询的入参
type ListQuery struct {
	Q    string // 模糊搜索关键字
	Page int    // 第几页，从 1 开始
	Size int    // 每页条数
}

// List 返回当前页数据 + 满足条件的总条数
//
// 两步走：
//  1. Count 数出总条数（前端算总页数要用）
//  2. Find 取出当前页数据
//
// 注意：入参是指针，下面修正 q.Page / q.Size 会同时改掉调用方的变量
func (s *Store) List(q *ListQuery) ([]Device, int64, error) {
	// ---------- 1. 参数兜底：非法值纠正成合理值，不报错 ----------
	if q.Page < 1 {
		q.Page = 1 // page=0 或负数会让 Offset 算出负值，SQL 报错
	}
	if q.Size < 1 || q.Size > 100 {
		q.Size = 10 // Limit(0) 查不出数据；上限 100 防止一次拉全表
	}

	// ---------- 2. 构造查询（这一步还没执行 SQL）----------
	// Model 只声明「操作 devices 表」，生成的是查询蓝图
	tx := s.db.Model(&Device{})
	if q.Q != "" {
		// LOWER(name)：让数据库里的名字转小写，实现大小写不敏感
		// LIKE ?   ：? 是占位符，防 SQL 注入（绝不能拼接字符串）
		// tx = tx.Where(...)：必须接住返回值，否则条件丢失
		//
		// ⚠️ 这里只有后置 %，是「前缀匹配」：搜 AP 能命中 AP1，搜 P1 命不中
		//    要「包含匹配」应写成 "%" + strings.ToLower(q.Q) + "%"
		tx = tx.Where("LOWER(name) LIKE ?", strings.ToLower(q.Q)+"%")
	}

	// ---------- 3. Count：数总条数 ----------
	// 生成 SELECT count(*) FROM devices WHERE ...
	// 必须是 int64：gorm 的 Count 签名就是 Count(*int64)，传 *int 编译报错
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err // 连总数都查不出来，查数据也没意义，直接返回
	}

	// ---------- 4. Find：取当前页数据 ----------
	// make([]Device, 0, q.Size)：len=0、cap=q.Size
	//   预分配内存避免反复扩容；空结果序列化成 [] 而不是 null，前端 .map 不会炸
	list := make([]Device, 0, q.Size)

	// 分页公式：(页码-1) × 每页条数 = 要跳过的条数
	//   第 1 页 Offset(0)  第 2 页 Offset(10)  第 3 页 Offset(20)
	// Order("id DESC")：按 ID 倒序，最新的排最前
	err := tx.Order("id DESC").
		Offset((q.Page - 1) * q.Size).
		Limit(q.Size).
		Find(&list).Error

	return list, total, err
}

// ---------------------------------------------------------------
// GetByID 按主键查一条
//
// 返回 *Device 而不是 Device：没查到时要能返回「空」，用 nil 表示
// 找不到时 error 是 gorm.ErrRecordNotFound（哨兵错误，用 errors.Is 判断）
func (s *Store) GetByID(id uint) (*Device, error) {
	var d Device

	// First(&d, id)：id 是主键值，gorm 自动生成 WHERE id = ?
	// 生成 SQL：SELECT * FROM devices WHERE id = 1 ORDER BY id LIMIT 1
	if err := s.db.First(&d, id).Error; err != nil {
		// 查不到不是「错误」而是「没数据」，但 gorm 用 error 表达
		// 调用方必须用 errors.Is(err, gorm.ErrRecordNotFound) 区分
		return nil, err
	}

	return &d, nil
}

// ---------------------------------------------------------------
// Create 插入一条
//
// 参数必须传指针：gorm 要把数据库生成的自增 ID 写回 d.ID
// 传值的话，写回的是副本，调用方拿到的 ID 永远是 0
// ---------------------------------------------------------------
func (s *Store) Create(d *Device) error {
	// 生成 SQL（SQLite 3.35+）：
	//   INSERT INTO devices (name, price, created_at) VALUES (?, ?, ?) RETURNING id
	// RETURNING id 就是回填机制：数据库把新 ID 直接返回给驱动
	//
	// 另外两个字段自动处理：
	//   - d.ID         → 回填成 1、2、3...
	//   - d.CreatedAt  → autoCreateTime tag 自动填当前毫秒时间戳
	//
	// 可能返回的错误：
	//   - UNIQUE constraint failed: devices.name  → 名称重复
	//   - NOT NULL constraint failed              → 必填字段为空
	return s.db.Create(d).Error
}

// ---------------------------------------------------------------
// Update 部分更新
//
// 用 map 而不是 struct 的原因：gorm 对 struct 会忽略零值字段
//
//	Updates(Device{Price: 0})            → price=0 被忽略，等于没更新
//	Updates(map[string]any{"price": 0})  → 正确更新成 0
//
// 返回 (受影响行数, 错误)：行数 0 表示 id 不存在，调用方据此返回 404
func (s *Store) Update(id uint, fields map[string]any) (int64, error) {
	// Model(&Device{}) 只声明表名，不会产生额外的 WHERE 条件
	// Where("id = ?", id) 是唯一的定位条件——漏掉它会更新全表
	// 生成 SQL：UPDATE devices SET name=?, price=? WHERE id = 1
	res := s.db.Model(&Device{}).Where("id = ?", id).Updates(fields)

	// RowsAffected 是 SQL 影响的行数
	//   1 = 改成功
	//   0 = id 不存在（SQL 执行成功，只是没匹配到数据）—— 不是错误
	return res.RowsAffected, res.Error
}

// ---------------------------------------------------------------
// Delete 按主键删除一条
//
// Device 没有 gorm.DeletedAt 字段，所以这是「硬删除」，数据真的没了
// 如果有 DeletedAt 字段，gorm 会自动变成「软删除」（UPDATE deleted_at）
// ---------------------------------------------------------------
func (s *Store) Delete(id uint) (int64, error) {
	// Delete(&Device{}, id)：第二个参数是主键值
	// 生成 SQL：DELETE FROM devices WHERE id = 1
	//
	// ⚠️ 如果写成 Delete(&Device{}) 不传条件，gorm 会拒绝执行
	//    报 WHERE conditions required——这是防止误删全表的保护
	res := s.db.Delete(&Device{}, id)

	// 同样用 RowsAffected 判断是否真的删到了
	return res.RowsAffected, res.Error
}

// ---------------------------------------------------------------
// BatchDelete 批量删除
//
// 传 []uint 时 gorm 自动展开成 IN 子句：
//
//	DELETE FROM devices WHERE id IN (1, 2, 3)
//
// 只发一条 SQL，比循环调用 Delete 快得多
// ---------------------------------------------------------------
func (s *Store) BatchDelete(ids []uint) (int64, error) {
	// 空切片必须提前拦：Delete(&Device{}, []uint{}) 可能退化成无条件全表删除
	if len(ids) == 0 {
		return 0, nil
	}

	res := s.db.Delete(&Device{}, ids)

	// RowsAffected 可能小于 len(ids)：传了不存在的 ID 时不算影响行数
	return res.RowsAffected, res.Error
}

/* ===== 验收评价（2026-12-15）=====
【定位】数据层。只依赖 gorm，不出现任何 gin 符号——分层红线达标。

【覆盖度】6 个方法齐全：List / GetByID / Create / Update / Delete / BatchDelete。
编译通过，go vet 无输出（gofmt -l 报本文件是 CRLF 换行符误报，非格式问题）。

【亮点】
- List 的 Count + Find 共用同一个 tx，条件保持一致，总数和列表不会对不上
- 参数兜底（Page<1、Size 越界）放在 storage 而不是 handler，调用方无需重复校验
- Update 用 map[string]any 而非 struct，规避了 gorm 忽略零值的老坑
- 全部返回 RowsAffected，交给上层判断 404，职责划分清楚
- BatchDelete 先拦空切片，防止退化成无条件全表删除

【待改进】
1. LIKE 缺前导 %：现在是前缀匹配，搜 "P1" 命中不了 "AP1"
   改法：tx.Where("LOWER(name) LIKE ?", "%"+strings.ToLower(q.Q)+"%")
2. 缺 context.Context：生产项目的仓储方法都该带 ctx，以支持超时与取消
3. 无事务包裹：批量写操作中途失败会部分生效，需要 db.Transaction
4. Device 无 DeletedAt 字段，当前是硬删除；加字段即可切换软删除
===== 验收评价结束 ===== */
