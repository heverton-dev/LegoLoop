#!/usr/bin/env python
import os
import json
import glob
from datetime import datetime

# Caminho para os arquivos de sessão no brain
brain_dir = r'C:\Users\trcnologia\.gemini\antigravity-cli\brain'

# Caminhos para arquivos de transcrição ou JSON de sessão
files_to_convert = []

# Buscar todos os arquivos JSON/JSONL dentro de cada subdiretório do brain
for subdir in os.listdir(brain_dir):
    subdir_path = os.path.join(brain_dir, subdir)
    if os.path.isdir(subdir_path):
        # Buscar arquivos JSON/JSONL
        json_files = glob.glob(os.path.join(subdir_path, '*.json')) + glob.glob(os.path.join(subdir_path, '*.jsonl'))
        files_to_convert.extend(json_files)

# Caminho de saída para os arquivos Markdown
output_dir = r'C:\Users\trcnologia\Desktop\LegoLoop\docs\session'

# Criar diretório de saída se não existir
os.makedirs(output_dir, exist_ok=True)

# Processar cada arquivo JSON/JSONL
for json_file in files_to_convert:
    # Extrair ID da sessão (nome do subdiretório)
    base_name = os.path.basename(os.path.dirname(json_file))
    
    # Extrair data do nome do arquivo
    data_str = datetime.now().strftime("%Y-%m-%d")
    
    # Criar nome do arquivo Markdown
    md_filename = f"{data_str}_{base_name}.md"
    md_path = os.path.join(output_dir, md_filename)
    
    # Ler o arquivo JSON
    with open(json_file, 'r', encoding='utf-8') as f:
        data = json.load(f)
    
    # Gerar conteúdo Markdown
    with open(md_path, 'w', encoding='utf-8') as f:
        f.write("# Sessão: " + base_name + "\n\n")
        f.write(json.dumps(data, indent=2))

print(f"Arquivos gerados em: {output_dir}")