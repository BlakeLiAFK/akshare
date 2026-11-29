package tool

import (
	"sync"
	"testing"
	"time"

	"github.com/dop251/goja"
)

func TestMaintenanceCalendarProgramReusable(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			compiled, err := compiledSinaCalendar()
			if err != nil {
				t.Error(err)
				return
			}
			vm := goja.New()
			if _, err = vm.RunProgram(compiled); err != nil {
				t.Error(err)
				return
			}
			if _, ok := goja.AssertFunction(vm.Get("d")); !ok {
				t.Error("missing decoder")
			}
			value, err := vm.RunString(`[new Date("2024-01-02T00:00:00Z"),"2024-01-03T00:00:00+08:00"]`)
			if err != nil {
				t.Error(err)
				return
			}
			dates := calendarDates(value)
			if len(dates) != 2 || dates[0].Date.Location() != time.UTC || dates[1].Date.Format(time.RFC3339) != "2024-01-02T16:00:00Z" {
				t.Errorf("unexpected dates: %+v", dates)
			}
		}()
	}
	wg.Wait()
}
