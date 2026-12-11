# Anticorpos — `legoloop-layers-extract`

- **AC-LEX-001 (Composição forçada):** Nunca chamar `layer.composite()` sem `layer_filter=lambda _: True` e `force=True`. Grupos raiz ocultos geram PNG transparente que parece preto.
- **AC-LEX-002 (Vetores):** Nunca rodar o motor sem `aggdraw`. Formas vetoriais falham com `ImportError`. O nó `e01_deps` barra esse caso.
- **AC-LEX-003 (PSD intocado):** Nunca alterar ou sobrescrever o `.psd` de origem. A escrita fica só dentro de `--output`.
- **AC-LEX-004 (Conclusão provada):** Nunca declarar a extração concluída sem `errors == 0`, `non_empty_pngs > 0` e `_preview_completo.png`. O nó `e03_validar` confere isso.
- **AC-LEX-005 (Limpeza com aprovação):** `--clean` em pasta já populada apaga dados. Peça aprovação humana antes.
