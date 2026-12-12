---
name: legoloop-ai-motion-graphics
description: Executa o Processo legoloop-ai-motion-graphics pelo comando legoloop exec.
---

# legoloop-ai-motion-graphics

Execute o Processo legoloop-ai-motion-graphics com o comando:

    legoloop exec legoloop-ai-motion-graphics

## Regras de Operação

- **Zero Stubs:** todo código gerado é funcional e testado.
- **Portões:** respeite a saída de exit code binário.

## Nós do processo

- n01_t01_types (Tipos, contrato e validação de Request), unit_no. Gate: `exit_code == 0 && file_exists('internal/motion/types.go') && file_exists('internal/motion/types_test.go')`.
- n02_t02_suggest (Motor de sugestão de repos por cenário), unit_no. Gate: `exit_code == 0 && file_exists('internal/motion/suggest.go') && file_exists('internal/motion/suggest_test.go')`.
- n03_t03_vet_e01 (Verificação estática do motor de seleção), unit_no. Gate: `exit_code == 0`.
- n04_sg_e01 (Stop-Gate Humano do Épico 01), parada humana. Gate: `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o Épico 02?')`.
- n05_t04_build (Gerador HTML/WebGL com Three.js), unit_no. Gate: `exit_code == 0 && file_exists('internal/motion/build.go') && file_exists('internal/motion/build_test.go')`.
- n06_t05_vet_e02 (Verificação estática do gerador HTML), unit_no. Gate: `exit_code == 0`.
- n07_sg_e02 (Stop-Gate Humano do Épico 02), parada humana. Gate: `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o Épico 03?')`.
- n08_t06_render (Captura de frames via Playwright), unit_no. Gate: `exit_code == 0 && file_exists('internal/motion/render.go') && file_exists('internal/motion/render_test.go')`.
- n09_t07_encode (Conversão frames → MP4 via FFmpeg), unit_no. Gate: `exit_code == 0 && file_exists('internal/motion/encode.go') && file_exists('internal/motion/encode_test.go')`.
- n10_t08_vet_e03 (Teste de integração com limite de tempo), unit_no. Gate: `exit_code == 0`.
- n11_sg_e03 (Stop-Gate Humano do Épico 03), parada humana. Gate: `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o Épico 04?')`.
- n12_t09_sync (Detecção de beats via Librosa), unit_no. Gate: `exit_code == 0 && file_exists('internal/motion/sync.go') && file_exists('scripts/beat_detect.py')`.
- n13_t10_vet_e04 (Verificação estática do sync de áudio), unit_no. Gate: `exit_code == 0`.
- n14_sg_e04 (Stop-Gate Humano do Épico 04), parada humana. Gate: `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o Épico 05?')`.
- n15_t11_skill (Skill canônica universal), script. Gate: `exit_code == 0 && file_exists('skills/ai-motion-graphics/SKILL.md')`.
- n16_t12_book (Livro Didático LegoPress), script. Gate: `exit_code == 0 && file_exists('docs/books/ai-motion-graphics/livro.json')`.
- n17_sg_final (Homologação Final (Regressão Global e Recompilação Fresca)), parada humana. Gate: `exit_code == 0 && file_exists('bin/legoloop.exe')`.
