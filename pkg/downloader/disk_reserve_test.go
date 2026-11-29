package downloader

import (
	"errors"
	"testing"

	"tgdown/pkg/config"
)

// Con una reserva imposible de cumplir (1 PB) la comprobación debe devolver el
// centinela que deja la descarga en pausa; sin reserva configurada, no corta
// nada aunque el disco esté lleno.
func TestCheckDiskReserve(t *testing.T) {
	eng := newTestEngine(t)

	eng.UpdateConfig(config.Config{
		DownloadFolder: eng.config.DownloadFolder,
		MinFreeSpace:   config.SpeedLimit{Value: 1 << 20, Unit: "GB"},
	})
	if err := eng.checkDiskReserve(true); !errors.Is(err, errDiskReserve) {
		t.Fatalf("checkDiskReserve = %v, se esperaba errDiskReserve", err)
	}

	eng.UpdateConfig(config.Config{
		DownloadFolder: eng.config.DownloadFolder,
		MinFreeSpace:   config.SpeedLimit{Value: 0, Unit: "GB"},
	})
	if err := eng.checkDiskReserve(true); err != nil {
		t.Fatalf("sin reserva, checkDiskReserve = %v, se esperaba nil", err)
	}
}

// La reserva se expresa con la misma pareja valor/unidad que el límite de
// velocidad; Bytes() es el único sitio que la traduce a bytes.
func TestSpeedLimitBytes(t *testing.T) {
	cases := []struct {
		limit config.SpeedLimit
		want  int64
	}{
		{config.SpeedLimit{Value: 0, Unit: "GB"}, 0},
		{config.SpeedLimit{Value: -1, Unit: "GB"}, 0},
		{config.SpeedLimit{Value: 1, Unit: "MB"}, 1024 * 1024},
		{config.SpeedLimit{Value: 5, Unit: "GB"}, 5 * 1024 * 1024 * 1024},
		{config.SpeedLimit{Value: 2, Unit: "XX"}, 0},
	}
	for _, c := range cases {
		if got := c.limit.Bytes(); got != c.want {
			t.Errorf("%+v.Bytes() = %d, se esperaba %d", c.limit, got, c.want)
		}
	}
}

// NormalizeConfig deja la unidad de la reserva en una de las conocidas y nunca
// con valor negativo: de eso depende que la comprobación de disco funcione.
func TestNormalizeMinFreeSpace(t *testing.T) {
	cfg := config.NormalizeConfig(config.Config{
		DownloadFolder: "x",
		MinFreeSpace:   config.SpeedLimit{Value: -3, Unit: " tb "},
	})
	if cfg.MinFreeSpace.Value != 0 {
		t.Errorf("MinFreeSpace.Value = %v, se esperaba 0", cfg.MinFreeSpace.Value)
	}
	if cfg.MinFreeSpace.Unit != "GB" {
		t.Errorf("MinFreeSpace.Unit = %q, se esperaba GB", cfg.MinFreeSpace.Unit)
	}
}
