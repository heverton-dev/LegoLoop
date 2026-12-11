# Teste do adaptador dag_v5.py. Uso: python -I teste_dag_v5.py [--acervo PASTA_PROCESSOS]
# Com --acervo, confere todo DAG v5 de PASTA/<slug>/ (exit 0 = tudo certo).
import copy, glob, importlib.util, json, os, sys, unittest

AQUI = os.path.dirname(os.path.abspath(__file__))
ACERVO = None
NOME_DAG = 'pipe' + 'line.dag.json'


def carregar():
    sys.dont_write_bytecode = True
    spec = importlib.util.spec_from_file_location('dag_v5', os.path.join(AQUI, 'dag_v5.py'))
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


V5 = {
    'dag_id': 'x-ir-v5', 'version': '1.0.0',
    'clusters': {'cluster_a': {'role': 'Papel A', 'lead_agent': 'lider', 'subagents': ['esp1', 'esp2']}},
    'ir_contract_registry': {'contracts': {'C1@1': {
        'required_fields': ['a', 'b'], 'preconditions': ['p'], 'postconditions': ['q']}}},
    'nodes': [
        {'id': 'n01_a', 'legacy_id': 'n00_a', 'cluster_id': 'cluster_a', 'depends_on': [], 'name': 'No A',
         'input_contracts': [], 'output_contracts': ['C1@1'],
         'runtime_binding': {'legacy_node': {
             'id': 'n00_a', 'name': 'No A', 'type': 'human_gate', 'depends_on': [],
             'context_in': [], 'context_out': ['a.json'], 'limits': {'timeout_seconds': 300}}}},
        {'id': 'n02_b', 'legacy_id': 'n01_b', 'cluster_id': 'cluster_a', 'depends_on': ['n01_a'], 'name': 'No B',
         'input_contracts': ['C1@1'], 'output_contracts': [],
         'runtime_binding': {'legacy_node': {
             'id': 'n01_b', 'name': 'No B', 'type': 'script', 'depends_on': ['n00_a'],
             'command': ['python', 'x.py'], 'context_in': ['a.json'], 'context_out': ['b.json']}}},
    ],
}

ANTIGO = {'id': 'x', 'nodes': [{'id': 'n00_a', 'name': 'No A', 'type': 'script', 'depends_on': []}],
          'clusters': [{'id': 'c', 'role': 'r'}], 'ir': {'contract_registry': {}}}


class TesteAdaptador(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.m = carregar()

    def test_formato_antigo_volta_o_mesmo_objeto(self):
        self.assertIs(self.m.adaptar(ANTIGO), ANTIGO)
        self.assertFalse(self.m.eh_v5(ANTIGO))

    def test_v5_e_reconhecido(self):
        self.assertTrue(self.m.eh_v5(V5))

    def test_v5_sem_legacy_node_nao_e_v5(self):
        d = copy.deepcopy(V5)
        del d['nodes'][1]['runtime_binding']['legacy_node']
        self.assertFalse(self.m.eh_v5(d))
        self.assertIs(self.m.adaptar(d), d)

    def test_nos_usam_ids_v5_e_campos_do_formato_antigo(self):
        out = self.m.adaptar(V5)
        a, b = out['nodes']
        self.assertEqual([a['id'], b['id']], ['n01_a', 'n02_b'])
        self.assertEqual(b['depends_on'], ['n01_a'])
        self.assertEqual((a['type'], b['type']), ('human_gate', 'script'))
        self.assertEqual(b['command'], ['python', 'x.py'])
        self.assertEqual(b['context_out'], ['b.json'])
        self.assertEqual(a['cluster'], 'cluster_a')
        self.assertEqual(a['legacy_id'], 'n00_a')

    def test_contrato_de_entrada_e_de_saida(self):
        a, b = self.m.adaptar(V5)['nodes']
        self.assertEqual(a['ir_contract'].get('output'), 'C1@1')
        self.assertIsNone(a['ir_contract'].get('input'))
        self.assertEqual(b['ir_contract'].get('input'), 'C1@1')
        self.assertIsNone(b['ir_contract'].get('output'))

    def test_clusters_viram_lista(self):
        self.assertEqual(self.m.adaptar(V5)['clusters'],
                         [{'id': 'cluster_a', 'role': 'Papel A', 'leader': 'lider', 'specialists': ['esp1', 'esp2']}])

    def test_contratos_mapeiam_required_e_invariants(self):
        c = self.m.adaptar(V5)['ir']['contract_registry']['C1@1']
        self.assertEqual(c['required'], ['a', 'b'])
        self.assertEqual(c['invariants'], ['q'])

    def test_entrada_nao_muda(self):
        antes = copy.deepcopy(V5)
        self.m.adaptar(V5)
        self.assertEqual(V5, antes)

    def test_prosa_com_ids_antigos_troca_por_ids_v5_com_aviso(self):
        d = self.m.adaptar(V5)
        P = {'nos': {'n00_a': {'como': 'x'}, 'n02_b': {'como': 'y'}}, 'etapas': [{'nos': ['n00_a', 'n02_b']}]}
        avisos = self.m.ajustar_prosa(P, d)
        self.assertEqual(sorted(P['nos']), ['n01_a', 'n02_b'])
        self.assertEqual(P['etapas'][0]['nos'], ['n01_a', 'n02_b'])
        self.assertEqual(len(avisos), 1)
        self.assertIn('n00_a', avisos[0])

    def test_prosa_com_ids_v5_nao_gera_aviso(self):
        d = self.m.adaptar(V5)
        P = {'nos': {'n01_a': {'como': 'x'}, 'n02_b': {'como': 'y'}}, 'etapas': [{'nos': ['n01_a', 'n02_b']}]}
        self.assertEqual(self.m.ajustar_prosa(P, d), [])


class TesteAcervo(unittest.TestCase):
    def test_todo_dag_v5_do_acervo(self):
        if not ACERVO:
            self.skipTest('sem --acervo')
        m = carregar()
        dags = nos = 0
        for arq in sorted(glob.glob(os.path.join(ACERVO, '*', NOME_DAG))):
            with open(arq, encoding='utf-8') as f:
                d = json.load(f)
            if not m.eh_v5(d):
                continue
            out = m.adaptar(d)
            ids = [n['id'] for n in out['nodes']]
            self.assertEqual(len(ids), len(set(ids)), arq)
            for n in out['nodes']:
                for campo in ('id', 'name', 'type'):
                    self.assertTrue(n.get(campo), '%s: nó sem %s' % (arq, campo))
                for dep in n.get('depends_on') or []:
                    self.assertIn(dep, ids, '%s: %s depende de id inexistente %s' % (arq, n['id'], dep))
            dags += 1
            nos += len(ids)
        self.assertGreater(dags, 0, 'nenhum DAG v5 em ' + ACERVO)
        print('acervo: %d DAGs v5, %d nós' % (dags, nos))


if __name__ == '__main__':
    if '--acervo' in sys.argv:
        i = sys.argv.index('--acervo')
        ACERVO = sys.argv[i + 1]
        del sys.argv[i:i + 2]
    unittest.main()
