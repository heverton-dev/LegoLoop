package templates_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/docs/templates"
	"github.com/heverton-dev/LegoLoop/internal/processo"
	"github.com/heverton-dev/LegoLoop/internal/routedag"
)

// dataFixaExemplo é a data da cadeia do template; fixa para o arquivo ser reproduzível.
var dataFixaExemplo = time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)

// TestTemplateRouteV3 cobre o AC-E04.1: a ROUTE v3 do template nasce da cadeia e converte no DAG do template v5.
func TestTemplateRouteV3(t *testing.T) {
	cadeia, err := processo.GerarCadeiaV5(processoExemplo(), dataFixaExemplo)
	if err != nil {
		t.Fatal(err)
	}
	conferirOuGravar(t, "TEMPLATE_ROUTE_V3.json", cadeia.RouteV3)
	if !bytes.Equal(templates.RouteV3(), cadeia.RouteV3) {
		t.Fatal("a ROUTE v3 embutida difere da cadeia")
	}
	convertido, _, err := routedag.ConverterV5(templates.RouteV3())
	if err != nil {
		t.Fatalf("ConverterV5: %v", err)
	}
	if !bytes.Equal(convertido, templates.DAGV5()) {
		t.Error("o DAG convertido da ROUTE v3 difere do TEMPLATE_DAG_V5.json")
	}
}
