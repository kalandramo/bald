// setting.go 是「可表态配置位」的显式值对象（A-8）：替代旧「值字段 + 影子
// set bool」三态编码。零值 = 未表态；Set 显式表态（契约不可覆写）；
// Fill 只在未显式表态时写入（契约映射、框架派生用它）——「谁可以覆盖谁」
// 由类型表达，不再靠调用方记得配一个 bool。
package api

// Setting 记录一个 T 型配置位的表态状态。零值可用（未表态）。
type Setting[T comparable] struct {
	value    T
	explicit bool
}

// Set 显式表态（业务声明；后续 Fill 不生效）。
func (s *Setting[T]) Set(v T) {
	s.value = v
	s.explicit = true
}

// Fill 写入派生/契约值：仅当未被显式表态时生效，且不改变表态状态。
func (s *Setting[T]) Fill(v T) {
	if !s.explicit {
		s.value = v
	}
}

// IsSet 报告业务是否显式表态。
func (s Setting[T]) IsSet() bool { return s.explicit }

// Value 返回当前值（未表态时为 T 零值）。
func (s Setting[T]) Value() T { return s.value }

// ValueOr 未显式表态且无值时取 def。
func (s Setting[T]) ValueOr(def T) T {
	var zero T
	if s.value == zero {
		return def
	}
	return s.value
}
