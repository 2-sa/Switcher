package actionlog

import (
	"errors"
	"testing"
)

func BenchmarkActionlogRecord(b *testing.B) {
	b.Run("Clean", func(b *testing.B) {
		Init()
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			Record("file:write", `C:\Program Files (x86)\Steam\config\loginusers.vdf`, "", nil)
		}
	})

	b.Run("WithValueAndError", func(b *testing.B) {
		Init()
		err := errors.New("access denied: open loginusers.vdf")
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			Record("file:write", `C:\Program Files (x86)\Steam\config\loginusers.vdf`, "ordinary_username", err)
		}
	})
}

func BenchmarkActionlogSnapshotPruned(b *testing.B) {
	b.Run("UnderLimit50", func(b *testing.B) {
		Init()
		for i := 0; i < 50; i++ {
			Record("file:write", `C:\Program Files (x86)\Steam\config\loginusers.vdf`, "ordinary_username", nil)
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = SnapshotPruned(DefaultPruneFirst, DefaultPruneLast)
		}
	})

	b.Run("OverLimit500", func(b *testing.B) {
		Init()
		for i := 0; i < 500; i++ {
			Record("file:write", `C:\Program Files (x86)\Steam\config\loginusers.vdf`, "ordinary_username", nil)
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = SnapshotPruned(DefaultPruneFirst, DefaultPruneLast)
		}
	})
}
