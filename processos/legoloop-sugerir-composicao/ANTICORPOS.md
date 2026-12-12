# Anticorpos — `legoloop-sugerir-composicao`

* **AC-SC-001 (Zero peças fantasma):** Só sugerir peças presentes em `registry_matrix.json` e deduplicar contra `processo.ProcessosDoCofre`.
* **AC-SC-002 (Nome seguro):** Todo `NomeSugerido` passa por `SanitizarNomeComposicao` (`legoloop-[a-z0-9-]+`).
* **AC-SC-003 (Escolha validada):** Índices fora de `1..N` retornam `suggest.ErrEscolhaInvalida` sem acionar `fabricar` ou `canonizar`.
