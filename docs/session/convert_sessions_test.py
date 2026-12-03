#!/usr/bin/env python
import os
import json
import glob
from datetime import datetime

# Caminho para arquivos JSON de sessão Agente
json_files = glob.glob(r'C:\Users\trcnologia\.gemini\antigravity-cli\brain\agy_*.json') + glob.glob(r'C:\Users\trcnologia\.claude\*.json')

# Caminho de saída para os arquivos Markdown
output_dir = r'C:\Users\trcnologia\Desktop\LegoLoop\docs\session'

# Criar diretório de saída se não existir
os.makedirs(output_dir, exist_ok=True)

# Processar cada arquivo JSON de sessão
for json_file in json_files:
    # Extrair nome do arquivo (sem extensão)
    base_name = os.path.splitext(os.path.basename(json_file))[0]
    
    # Extrair data do nome do arquivo
    data_str = base_name.split('_')[-1] if '_' in base_name else datetime.now().strftime("%Y-%m-%d")
    
    # Criar nome do arquivo Markdown
    md_filename = f"{data_str}_{base_name}.md"
    md_path = os.path.join(output_dir, md_filename)
    
    # Ler o arquivo JSON
    with open(json_file, 'r', encoding='utf-8') as f:
        data = json.load(f)
    
    # Gerar conteúdo Markdown
    with open(md_path, 'w', encoding='utf-8') as f:
        f.write("# " + base_name + "\n\n")
        f.write(json.dumps(data, indent=2))

print(f"Arquivos gerados em: {output_dir}")