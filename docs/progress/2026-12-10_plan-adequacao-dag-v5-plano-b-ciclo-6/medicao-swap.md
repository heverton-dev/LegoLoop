# Medicao do swap dos 51 Processos (TICK-00.2)

Data: 2026-12-10. Metodo: copia inviavel (`docs` tem 12533 MB), entao swap real dos 51 com `legoloop-b4.exe migrar-v5 <slug> --swap`, `go test -count=1` nos 102 pacotes em 5 blocos, e reverter dos 51.

## Resultado
- 51 trocados (rc 0 em todos). `espinha verificar`: 0 linhas.
- 15 testes vermelhos em 6 pacotes. Os demais pacotes passaram, inclusive `internal/migrar`, `internal/dag` e `internal/gate`.
- Reversao: 51 revertidos. Hash de 593 arquivos de `processos/` identico ao de antes (`diff` com 0 linhas). `git status` limpo fora de `docs/`.

## Lista de vermelhos
- artefato (1): TestCadeiaFabricacaoDAGsCompostosValidos.
- cli (9): TestCicloContratoEncadeia, TestDAGAutomacaoTemDozeNosNaOrdem, TestDeployDependeDasTresAuditoriasNosDoisDAGs, TestNosDeterministicosSaoScriptSemModelo, TestComandosDosNosChamamOsVerbosNovos, TestN03PassaOCaminhoExplicitoDosPromptsDeAfunilamento, TestDAGHarnessContinuaAteOCatalogo, TestCadernoFicaEntreAsAuditoriasEODeploy, TestNoDoCadernoEDeterministicoComRecibo.
- espinha (1): TestVerificarUmDAGLeOV5ComoOLegado.
- golden (1): TestVideoREALigaTranscreverEmN02ERelatorioEmN03.
- processo (1): TestCadeiaV5Pequeno.
- studioapps (2): TestHarnessDAGTemOsTresNosEmOrdem, TestHarnessDAGNaoDependeDoChrome.

## Arquivos de apoio (scratchpad)
- Hashes antes e depois: `c6_antes.txt`, `c6_depois.txt`. Saidas dos testes: `m1.out` a `m5.out`.
