package migrar

import (
	"errors"
	"path"
	"path/filepath"
	"sort"
)

// ErrSemPiloto indica que nenhum Processo vivo cumpre a regra do piloto (R4).
var ErrSemPiloto = errors.New("migrar: nenhum Processo vivo aceito tem script, skill e stop_gate sem subprocesso")

const (
	ondaUmMinNos = 3
	ondaUmMaxNos = 7
)

// slugDaLinha extrai o slug do Processo do caminho do DAG legado.
func slugDaLinha(l Linha) string {
	return path.Base(path.Dir(filepath.ToSlash(l.Caminho)))
}

func temBloqueio(l Linha, bloqueio string) bool {
	for _, b := range l.Bloqueios {
		if b == bloqueio {
			return true
		}
	}
	return false
}

// processosVivos devolve as linhas C1 sem subprocesso, em ordem de nós e depois de slug.
func processosVivos(raiz string) ([]Linha, error) {
	return linhasVivas(raiz, false)
}

// linhasVivas devolve as linhas C1, em ordem de nós e depois de slug.
// Com comSubprocesso falso, tira as que têm subprocesso.
func linhasVivas(raiz string, comSubprocesso bool) ([]Linha, error) {
	inv, err := GerarInventario(raiz)
	if err != nil {
		return nil, err
	}
	var vivos []Linha
	for _, l := range inv.Linhas {
		if l.Classe == ClasseVivo && (comSubprocesso || !temBloqueio(l, "subprocesso")) {
			vivos = append(vivos, l)
		}
	}
	sort.Slice(vivos, func(i, j int) bool {
		if vivos[i].Nos != vivos[j].Nos {
			return vivos[i].Nos < vivos[j].Nos
		}
		return slugDaLinha(vivos[i]) < slugDaLinha(vivos[j])
	})
	return vivos, nil
}

// aceitoNoDryRun informa se o Processo passa no dry-run completo do ciclo 1.
func aceitoNoDryRun(raiz, slug string) bool {
	rel, _, err := SimularV5(filepath.Join(raiz, "processos"), slug)
	return err == nil && rel.Aceito
}

// SelecionarPiloto devolve o menor Processo vivo aceito com script, skill e stop_gate (R4).
func SelecionarPiloto(raiz string) (string, error) {
	vivos, err := processosVivos(raiz)
	if err != nil {
		return "", err
	}
	for _, l := range vivos {
		if l.Nos >= ondaUmMinNos && l.Tipos["script"] > 0 && l.Tipos["skill"] > 0 && l.Tipos["stop_gate"] > 0 && aceitoNoDryRun(raiz, slugDaLinha(l)) {
			return slugDaLinha(l), nil
		}
	}
	return "", ErrSemPiloto
}

// SelecionarOndaDois devolve, em ordem de slug, os Processos vivos aceitos com mais de 7 nós,
// com ou sem subprocesso.
func SelecionarOndaDois(raiz string) ([]string, error) {
	return selecionarVivosAceitos(raiz, func(l Linha) bool { return l.Nos > ondaUmMaxNos })
}

// SelecionarOndaTres devolve, em ordem de slug, os Processos vivos aceitos com subprocesso e até 7 nós.
// Os com subprocesso e mais de 7 nós já estão na onda 2.
func SelecionarOndaTres(raiz string) ([]string, error) {
	return selecionarVivosAceitos(raiz, func(l Linha) bool {
		return temBloqueio(l, "subprocesso") && l.Nos <= ondaUmMaxNos
	})
}

// selecionarVivosAceitos filtra as linhas C1 (com subprocesso incluído) pela regra e pelo dry-run.
func selecionarVivosAceitos(raiz string, regra func(Linha) bool) ([]string, error) {
	vivos, err := linhasVivas(raiz, true)
	if err != nil {
		return nil, err
	}
	onda := []string{}
	for _, l := range vivos {
		s := slugDaLinha(l)
		if regra(l) && aceitoNoDryRun(raiz, s) {
			onda = append(onda, s)
		}
	}
	sort.Strings(onda)
	return onda, nil
}

// SelecionarOndaUm devolve, em ordem de slug, os Processos vivos aceitos de 3 a 7 nós sem subprocesso,
// menos o piloto (R5).
func SelecionarOndaUm(raiz string) ([]string, error) {
	piloto, err := SelecionarPiloto(raiz)
	if err != nil {
		return nil, err
	}
	vivos, err := processosVivos(raiz)
	if err != nil {
		return nil, err
	}
	onda := []string{}
	for _, l := range vivos {
		s := slugDaLinha(l)
		if l.Nos >= ondaUmMinNos && l.Nos <= ondaUmMaxNos && s != piloto && aceitoNoDryRun(raiz, s) {
			onda = append(onda, s)
		}
	}
	sort.Strings(onda)
	return onda, nil
}
