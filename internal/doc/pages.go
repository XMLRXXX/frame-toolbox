package doc

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// ParsePagesSpec 解析页码文本，如 "1-3,5"。
// 返回：页码列表（升序去重）、是否表示全部（spec 为空）、错误。
// total>0 时校验越界。
func ParsePagesSpec(spec string, total int) ([]int, bool, error) {
	s := strings.TrimSpace(spec)
	if s == "" {
		return nil, true, nil
	}
	s = strings.NewReplacer("，", ",", "、", ",", "；", ",", ";", ",", " ", ",").Replace(s)
	seen := map[int]bool{}
	var out []int
	for _, tok := range strings.Split(s, ",") {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		if i := strings.IndexAny(tok, "-~"); i >= 0 {
			a, err1 := strconv.Atoi(strings.TrimSpace(tok[:i]))
			b, err2 := strconv.Atoi(strings.TrimSpace(tok[i+1:]))
			if err1 != nil || err2 != nil || a <= 0 || b <= 0 {
				return nil, false, fmt.Errorf("页码格式不对：%s（示例 1-3,5）", tok)
			}
			if a > b {
				a, b = b, a
			}
			if total > 0 && b > total {
				return nil, false, fmt.Errorf("页码 %d 超出范围（共 %d 页）", b, total)
			}
			for p := a; p <= b; p++ {
				if !seen[p] {
					seen[p] = true
					out = append(out, p)
				}
			}
			continue
		}
		p, err := strconv.Atoi(tok)
		if err != nil || p <= 0 {
			return nil, false, fmt.Errorf("页码格式不对：%s（示例 1-3,5）", tok)
		}
		if total > 0 && p > total {
			return nil, false, fmt.Errorf("页码 %d 超出范围（共 %d 页）", p, total)
		}
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return nil, false, fmt.Errorf("没有有效的页码")
	}
	sort.Ints(out)
	return out, false, nil
}

// pageRanges 把升序页码合并成连续区间 [[1,3],[5,5]]
func pageRanges(pages []int) [][2]int {
	var rs [][2]int
	for _, p := range pages {
		if n := len(rs); n > 0 && p == rs[n-1][1]+1 {
			rs[n-1][1] = p
		} else {
			rs = append(rs, [2]int{p, p})
		}
	}
	return rs
}

// PageSpecStrings 页码列表 → pdfcpu 需要的 []string
func PageSpecStrings(pages []int) []string {
	out := make([]string, len(pages))
	for i, p := range pages {
		out[i] = strconv.Itoa(p)
	}
	return out
}