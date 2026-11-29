// Package eastmoney implements Eastmoney quote protocol helpers.
package eastmoney

import (
	"fmt"
	"maps"
	"strconv"
	"time"

	"github.com/BlakeLiAFK/akshare/utils"
	"github.com/tidwall/gjson"
)

// List retrieves every page of an Eastmoney market snapshot or returns an error.
func List(endpoint string, params, headers map[string]string) ([]gjson.Result, error) {
	params = maps.Clone(params)
	if params == nil {
		params = make(map[string]string)
	}
	params["pz"] = "100"
	items := []gjson.Result{}
	seen := map[string]bool{}
	var expected int64
	for page := 1; page <= 250; page++ {
		if page > 1 {
			time.Sleep(500 * time.Millisecond)
		}
		params["pn"] = strconv.Itoa(page)
		resp, err := utils.GetWithHeaders(endpoint, params, headers)
		if err != nil {
			return nil, fmt.Errorf("行情第 %d 页: %w", page, err)
		}
		body := resp.Body()
		result := gjson.GetBytes(body, "data")
		total, diff := result.Get("total"), result.Get("diff")
		count, countErr := strconv.ParseInt(total.Raw, 10, 64)
		if !gjson.ValidBytes(body) || countErr != nil || count < 0 {
			return nil, fmt.Errorf("行情第 %d 页: 缺少有效总数", page)
		}
		if page == 1 {
			expected = count
		} else if count != expected {
			return nil, fmt.Errorf("行情第 %d 页: 数据总数从 %d 变为 %d", page, expected, count)
		}
		if expected == 0 && page == 1 && (diff.Raw == "null" || diff.IsArray() && len(diff.Array()) == 0) {
			return items, nil
		}
		if !diff.IsArray() && !diff.IsObject() {
			return nil, fmt.Errorf("行情第 %d 页: 缺少有效列表", page)
		}
		before := len(items)
		var invalid bool
		diff.ForEach(func(_, row gjson.Result) bool {
			code := row.Get("f12").String()
			key := row.Get("f13").String() + ":" + code
			if !row.IsObject() || code == "" || seen[key] {
				invalid = true
				return false
			}
			seen[key] = true
			items = append(items, row)
			return true
		})
		if invalid || len(items) == before {
			return nil, fmt.Errorf("行情第 %d 页: 空页、重复或无效股票代码", page)
		}
		if int64(len(items)) == expected {
			return items, nil
		}
		if int64(len(items)) > expected {
			return nil, fmt.Errorf("行情第 %d 页: 数据条数超过总数", page)
		}
	}
	return nil, fmt.Errorf("行情分页超过安全上限")
}
