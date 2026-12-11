// Package oraculo54 congela os 4 arquivos da DAG IR-First v5.4 e confere o hash de cada um.
// A v5.4 acrescenta o achado A7 (linter determinístico em todo nó agêntico).
// O oráculo v5.3 (pacote oraculo) não muda.
package oraculo54

import "github.com/heverton-dev/LegoLoop/internal/dag/v5/oraculo"

// HashesV54 devolve um mapa novo com o nome de cada arquivo do oráculo v5.4 e o sha256 aceito (bytes com LF).
// É função, e não variável global, para ninguém mudar o hash aceito em tempo de execução.
func HashesV54() map[string]string {
	return map[string]string{
		`validate_dag_ir_v5.4.py`:            `a6b3e5c72648a3f14b73e97ffc374e9b717994542aced636dff7a26092777f4f`,
		`dag-ir-v5.4.schema.json`:            `a083cd6c1be24a8831f23dd4137e444f5358ed157f296b8ec583a5fd7f93fae8`,
		`mandatory-rules.md`:                 `c77e4d159ac3ad1d760c2756c656f630fd265e1a7b59ca481a093c4ad11d8f38`,
		`pipeline.dag.ir.v5.4.template.json`: `fb324ca5076d0a562c5a14688a6a396b1c49725193194a83b7342eee59d9bb8d`,
	}
}

// Verificar confere os 4 arquivos de dir contra Esperado. Só lê.
func Verificar(dir string) error {
	return oraculo.VerificarOraculo(dir, HashesV54())
}
