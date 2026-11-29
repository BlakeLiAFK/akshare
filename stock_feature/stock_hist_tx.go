package stock_feature

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/BlakeLiAFK/akshare/utils"
	"github.com/go-gota/gota/dataframe"
)

const tencentDailyURL = "https://proxy.finance.qq.com/ifzqgtimg/appstock/app/newfqkline/get"

// StockZhAHistTx 腾讯财经 A 股日线。日期可用 YYYYMMDD 或 YYYY-MM-DD。
// adjust 接受 ""（不复权）、"qfq" 和 "hfq"；成交量统一为股。
func StockZhAHistTx(symbol, startDate, endDate, adjust string) (dataframe.DataFrame, error) {
	symbol, err := normalizeTencentSymbol(symbol)
	if err != nil {
		return dataframe.DataFrame{}, err
	}
	if adjust != "" && adjust != "qfq" && adjust != "hfq" {
		return dataframe.DataFrame{}, fmt.Errorf("腾讯 K 线: 无效复权方式 %q", adjust)
	}
	start, err := parseTencentDate(startDate)
	if err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("开始日期: %w", err)
	}
	end, err := parseTencentDate(endDate)
	if err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("结束日期: %w", err)
	}
	if end.Before(start) {
		return dataframe.DataFrame{}, fmt.Errorf("腾讯 K 线: 结束日期早于开始日期")
	}
	// Markets in this API have no listed data before 1990; futures dates have no trading rows.
	lower := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	if start.Before(lower) {
		start = lower
	}
	today := time.Now().In(time.FixedZone("CST", 8*60*60))
	if y, m, d := today.Date(); end.After(time.Date(y, m, d, 0, 0, 0, 0, time.UTC)) {
		end = time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	}
	records := map[string][]string{}
	// The provider caps an individual response at 640 rows. Two calendar years
	// contain fewer than 640 exchange sessions; filter out any extra rows returned.
	for year := start.Year(); !end.Before(start) && year <= end.Year(); year += 2 {
		from := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(year+1, 12, 31, 0, 0, 0, 0, time.UTC)
		resp, err := utils.Get(tencentDailyURL, map[string]string{
			"_var":  fmt.Sprintf("kline_day%s%d", adjust, year),
			"param": fmt.Sprintf("%s,day,%s,%s,640,%s", symbol, from.Format(time.DateOnly), to.Format(time.DateOnly), adjust),
			"r":     "0.8205512681390605",
		})
		if err != nil {
			return dataframe.DataFrame{}, fmt.Errorf("腾讯 K 线 %s %d: %w", symbol, year, err)
		}
		rows, err := decodeTencentKLines(resp.Body(), symbol, adjust)
		if err != nil {
			return dataframe.DataFrame{}, fmt.Errorf("腾讯 K 线 %s %d: %w", symbol, year, err)
		}
		for _, row := range rows {
			d, err := time.Parse(time.DateOnly, row[0])
			if err != nil {
				return dataframe.DataFrame{}, fmt.Errorf("腾讯 K 线日期 %q: %w", row[0], err)
			}
			if !d.Before(start) && !d.After(end) && !d.Before(from) && !d.After(to) {
				records[row[0]] = row
			}
		}
	}
	dates := make([]string, 0, len(records))
	for date := range records {
		dates = append(dates, date)
	}
	sort.Strings(dates)
	out := [][]string{{"日期", "开盘", "收盘", "最高", "最低", "成交量"}}
	for _, d := range dates {
		out = append(out, records[d])
	}
	return dataframe.LoadRecords(out), nil
}

func parseTencentDate(s string) (time.Time, error) {
	if len(s) == 8 {
		return time.Parse("20060102", s)
	}
	return time.Parse(time.DateOnly, s)
}

func normalizeTencentSymbol(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if strings.HasPrefix(s, "sh") || strings.HasPrefix(s, "sz") || strings.HasPrefix(s, "bj") {
		if len(s) == 8 && strings.Trim(s[2:], "0123456789") == "" {
			return s, nil
		}
	} else if len(s) == 6 && strings.Trim(s, "0123456789") == "" {
		switch {
		case strings.HasPrefix(s, "43"), strings.HasPrefix(s, "44"), strings.HasPrefix(s, "83"), strings.HasPrefix(s, "87"), strings.HasPrefix(s, "88"), strings.HasPrefix(s, "92"):
			return "bj" + s, nil
		case strings.ContainsRune("569", rune(s[0])):
			return "sh" + s, nil
		case strings.ContainsRune("0123", rune(s[0])):
			return "sz" + s, nil
		}
	}
	return "", fmt.Errorf("腾讯 K 线: 无效代码 %q", s)
}

func decodeTencentKLines(b []byte, symbol, adjust string) ([][]string, error) {
	text := strings.TrimSpace(string(b))
	if !strings.HasPrefix(text, "{") {
		k := strings.IndexByte(text, '=')
		if k < 0 || !strings.HasPrefix(strings.TrimSpace(text[:k]), "kline_day") {
			return nil, fmt.Errorf("无法识别腾讯 K 线响应")
		}
		text = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(text[k+1:]), ";"))
	}
	var payload struct {
		Code *int
		Data map[string]map[string]json.RawMessage
	}
	if err := json.Unmarshal([]byte(text), &payload); err != nil {
		return nil, fmt.Errorf("解析腾讯响应: %w", err)
	}
	if payload.Code == nil || *payload.Code != 0 {
		return nil, fmt.Errorf("腾讯数据源拒绝 K 线请求")
	}
	data, ok := payload.Data[symbol]
	if !ok {
		return nil, fmt.Errorf("腾讯响应未包含请求代码 %s", symbol)
	}
	key := adjust + "day"
	raw, ok := data[key]
	// Tencent may use day when the requested range has no adjustment events.
	if !ok && adjust != "" {
		raw, ok = data["day"]
	}
	if !ok || len(raw) == 0 || raw[0] != '[' {
		return nil, fmt.Errorf("腾讯响应缺少有效的 %s 列表", key)
	}
	var input [][]json.RawMessage
	if err := json.Unmarshal(raw, &input); err != nil {
		return nil, err
	}
	output := make([][]string, 0, len(input))
	for i, row := range input {
		if len(row) < 6 {
			return nil, fmt.Errorf("第 %d 条腾讯 K 线字段不足", i+1)
		}
		values := make([]string, 6)
		for j := range values {
			if err := json.Unmarshal(row[j], &values[j]); err != nil {
				if j == 0 {
					return nil, fmt.Errorf("第 %d 条腾讯 K 线日期不是字符串", i+1)
				}
				values[j] = string(row[j])
			}
			if j > 0 {
				number, err := strconv.ParseFloat(values[j], 64)
				if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
					return nil, fmt.Errorf("第 %d 条腾讯 K 线数值无效", i+1)
				}
				if j == 5 && !strings.HasPrefix(symbol, "sh688") && !strings.HasPrefix(symbol, "sh689") {
					values[j] = strconv.FormatFloat(number*100, 'f', -1, 64)
				}
			}
		}
		output = append(output, values)
	}
	return output, nil
}
