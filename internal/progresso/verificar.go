package progresso

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Achado descreve uma divergência entre o arquivo de progresso e a realidade.
type Achado struct {
	Regra  string `json:"regra"`
	Ticket string `json:"ticket,omitempty"`
	Motivo string `json:"motivo"`
}

// OpcoesVerificar parametriza Verificar.
type OpcoesVerificar struct {
	Agora       time.Time
	IdadeMaxima time.Duration // Ticket IN_PROGRESS mais antigo que isto é órfão; 0 desliga a checagem
	Espelho     *string       // conteúdo atual do .md; nil não confere o espelho
}

// Verificar confere a coerência do progresso sem executar nenhum comando.
func Verificar(p Progresso, opt OpcoesVerificar) []Achado {
	achados := achadosEstrutura(p)
	achados = append(achados, achadosTickets(p)...)
	achados = append(achados, achadosEspelho(p, opt.Espelho)...)
	for _, id := range Orfaos(p, opt.Agora, opt.IdadeMaxima) {
		achados = append(achados, Achado{Regra: `orfao`, Ticket: id, Motivo: `IN_PROGRESS sem registro recente`})
	}
	return achados
}

func achadosEstrutura(p Progresso) []Achado {
	var out []Achado
	if p.Schema != SchemaVersao {
		out = append(out, Achado{Regra: `schema-invalido`, Motivo: fmt.Sprintf(`schema %q, esperado %q`, p.Schema, SchemaVersao)})
	}
	calc := p
	calc.RecalcularResumo()
	if calc.Resumo != p.Resumo {
		out = append(out, Achado{Regra: `resumo-divergente`, Motivo: fmt.Sprintf(`resumo %+v, recalculado %+v`, p.Resumo, calc.Resumo)})
	}
	return out
}

func achadosTickets(p Progresso) []Achado {
	var out []Achado
	vistos := make(map[string]bool, len(p.Tickets))
	for _, it := range p.Tickets {
		if vistos[it.ID] {
			out = append(out, Achado{Regra: `ticket-duplicado`, Ticket: it.ID, Motivo: `ID repetido`})
		}
		vistos[it.ID] = true
		if it.Estado == EstadoAprovado && it.ExitCode != 0 {
			out = append(out, Achado{Regra: `aprovado-sem-exit-zero`, Ticket: it.ID, Motivo: fmt.Sprintf(`PASSED com exit_code %d`, it.ExitCode)})
		}
		if strings.TrimSpace(it.Comando) == `` {
			out = append(out, Achado{Regra: `sem-comando`, Ticket: it.ID, Motivo: `sem comando de verificação`})
		}
	}
	return out
}

func achadosEspelho(p Progresso, atual *string) []Achado {
	if atual == nil {
		return nil
	}
	p.RecalcularResumo()
	if normalizarQuebras(*atual) != normalizarQuebras(RenderizarMarkdown(p)) {
		return []Achado{{Regra: `espelho-divergente`, Motivo: `o .md difere do que o JSON gera`}}
	}
	return nil
}

func normalizarQuebras(s string) string {
	return strings.ReplaceAll(s, "\r\n", "\n")
}

// Orfaos lista os Tickets IN_PROGRESS sem registro dentro da idade máxima (sessão que caiu).
func Orfaos(p Progresso, agora time.Time, idade time.Duration) []string {
	if idade <= 0 {
		return nil
	}
	var ids []string
	for _, it := range p.Tickets {
		if it.Estado != EstadoEmAndamento {
			continue
		}
		t, err := time.Parse(time.RFC3339, it.AtualizadoEm)
		if err != nil || agora.Sub(t) > idade {
			ids = append(ids, it.ID)
		}
	}
	return ids
}

// Sondar roda o Gate dos Tickets não aprovados sem alterar o estado e devolve os que já passam.
func Sondar(ctx context.Context, p Progresso, dir string, execFn Executor) []Achado {
	if execFn == nil {
		execFn = ExecutorPadrao
	}
	var out []Achado
	for _, it := range p.Tickets {
		if it.Estado == EstadoAprovado || strings.TrimSpace(it.Comando) == `` {
			continue
		}
		if code, _, err := execFn(ctx, dir, it.Comando); err == nil && code == 0 {
			out = append(out, Achado{Regra: `gate-verde-sem-aprovacao`, Ticket: it.ID, Motivo: `o Gate passa, mas o estado é ` + it.Estado})
		}
	}
	return out
}

// ReconciliarOrfaos reexecuta o Gate de cada órfão: verde vira PASSED, vermelho volta a PENDING.
func ReconciliarOrfaos(ctx context.Context, p *Progresso, dir, agora string, ids []string, execFn Executor) {
	for _, id := range ids {
		if passou, _ := ValidarTicket(ctx, p, id, dir, agora, execFn); !passou {
			reabrir(p, id, agora)
		}
	}
}

func reabrir(p *Progresso, id, agora string) {
	idx := buscarIndice(p.Tickets, id)
	if idx < 0 {
		return
	}
	it := &p.Tickets[idx]
	it.Estado = EstadoPendente
	it.Responsavel = ``
	it.Prova = resumirSaida(`órfão reaberto: ` + it.Prova)
	it.AtualizadoEm = agora
	p.AtualizadoEm = agora
	p.RecalcularResumo()
}

var (
	// ErrIDDuplicado indica colisão de IDs (exatos ou canônicos) no DAG ou em progresso.json.
	ErrIDDuplicado = errors.New(`id duplicado`)
	// ErrNoOrfao indica um nó do DAG sem Ticket correspondente em progresso.json.
	ErrNoOrfao = errors.New(`no do DAG sem ticket no progresso`)
	// ErrTicketOrfao indica um Ticket em progresso.json sem nó correspondente no DAG.
	ErrTicketOrfao = errors.New(`ticket do progresso sem no no DAG`)
)

// ValidarConsistenciaDAG garante bijeção entre os nós do DAG e os Tickets de progresso.json,
// rejeitando IDs duplicados ou órfãos sem alterar o estado salvo.
func ValidarConsistenciaDAG(p Progresso, dagIDs []string) error {
	dagMap, err := indexarIDsDAG(dagIDs)
	if err != nil {
		return err
	}
	progMap, err := indexarTicketsProgresso(p.Tickets)
	if err != nil {
		return err
	}
	for canon, orig := range dagMap {
		if _, ok := progMap[canon]; !ok {
			return fmt.Errorf("%w: %s", ErrNoOrfao, orig)
		}
	}
	for canon, orig := range progMap {
		if _, ok := dagMap[canon]; !ok {
			return fmt.Errorf("%w: %s", ErrTicketOrfao, orig)
		}
	}
	return nil
}

func indexarIDsDAG(dagIDs []string) (map[string]string, error) {
	mapa := make(map[string]string, len(dagIDs))
	for _, id := range dagIDs {
		canon := IDCanonico(id)
		if prev, dup := mapa[canon]; dup {
			return nil, fmt.Errorf("%w no DAG: %s e %s", ErrIDDuplicado, prev, id)
		}
		mapa[canon] = id
	}
	return mapa, nil
}

func indexarTicketsProgresso(tickets []ItemTicket) (map[string]string, error) {
	mapa := make(map[string]string, len(tickets))
	for _, it := range tickets {
		canon := IDCanonico(it.ID)
		if prev, dup := mapa[canon]; dup {
			return nil, fmt.Errorf("%w no progresso: %s e %s", ErrIDDuplicado, prev, it.ID)
		}
		mapa[canon] = it.ID
	}
	return mapa, nil
}

// AtualizarComValidacaoDAG aplica fn apenas se DAG e progresso.json forem consistentes,
// garantindo que erros de consistência não corrompam o arquivo salvo.
func AtualizarComValidacaoDAG(caminhoJSON string, dagIDs []string, fn func(*Progresso) error) error {
	return Atualizar(caminhoJSON, func(p *Progresso) error {
		if err := ValidarConsistenciaDAG(*p, dagIDs); err != nil {
			return err
		}
		if fn != nil {
			if err := fn(p); err != nil {
				return err
			}
		}
		return ValidarConsistenciaDAG(*p, dagIDs)
	})
}
