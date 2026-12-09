package main

// Entry は家計簿の1記録を表す
// Kind で収入/支出を区別用
type Entry struct {
	Id          int     `json:"id"`
	Kind        string  `json:"kind"`        // income | expense
	Category    string  `json:"category"`    // 食費 / 住居 / 交通 ...
	Subcategory string  `json:"subcategory"` // 細分類（任意）
	Title       string  `json:"title"`       // 項目名
	Memo        string  `json:"memo"`        // 備考
	Amount      float64 `json:"amount"`      // 金額（円、小数可）
	Account     string  `json:"account"`     // cash / card / savings ...
	Date        string  `json:"date"`        // YYYY-MM-DD
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

// Accountは口座や財布などのお金を保管する場所
type Account struct {
	Id             int    `json:"id"`
	Name           string `json:"name"`
	InitialBalance int    `json:"initial_balance"` // 開始時残高
	SortOrder      int    `json:"sort_order"`      // 表示順
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

type Category struct {
	Id        int    `json:"id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`       // 収入か支出か
	Color     string `json:"color"`      // グラフの色
	SortOrder int    `json:"sort_order"` // 表示順
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
