# Adaptador de DAG v5 para o formato que gerar_dossie.py e verificar_dossie.py leem.
# Os dois scripts carregam este arquivo por caminho (python -I não importa arquivo vizinho).
# DAG que não é v5 passa sem mudar: adaptar devolve o mesmo objeto.
import copy


def eh_v5(d):
    nos = d.get('nodes') if isinstance(d, dict) else None
    if not nos or 'ir_contract_registry' not in d:
        return False
    return all(isinstance((n.get('runtime_binding') or {}).get('legacy_node'), dict) for n in nos)


def _no(n):
    out = copy.deepcopy(n['runtime_binding']['legacy_node'])
    out['id'] = n['id']
    out['depends_on'] = list(n.get('depends_on') or [])
    out['name'] = out.get('name') or n.get('name') or n['id']
    if n.get('cluster_id'):
        out['cluster'] = n['cluster_id']
    ic = {}
    if n.get('input_contracts'):
        ic['input'] = n['input_contracts'][0]
    if n.get('output_contracts'):
        ic['output'] = n['output_contracts'][0]
    if ic:
        out['ir_contract'] = ic
    if n.get('legacy_id'):
        out['legacy_id'] = n['legacy_id']
    return out


def _clusters(cl):
    if isinstance(cl, list):
        return copy.deepcopy(cl)
    return [{'id': k, 'role': v.get('role', ''), 'leader': v.get('lead_agent'),
             'specialists': list(v.get('subagents') or [])} for k, v in (cl or {}).items()]


def _contrato(v):
    out = copy.deepcopy(v)
    out['required'] = list(v.get('required_fields') or [])
    out['invariants'] = list(v.get('postconditions') or [])
    return out


def adaptar(d):
    if not eh_v5(d):
        return d
    out = {k: copy.deepcopy(v) for k, v in d.items() if k not in ('nodes', 'clusters', 'ir_contract_registry')}
    out['nodes'] = [_no(n) for n in d['nodes']]
    out['clusters'] = _clusters(d.get('clusters'))
    contratos = (d['ir_contract_registry'] or {}).get('contracts') or {}
    out['ir'] = {'contract_registry': {k: _contrato(v) for k, v in contratos.items()}}
    return out


def ajustar_prosa(P, d):
    """Troca id antigo (legacy_id) por id v5 em P['nos'] e P['etapas'][].nos. Devolve a lista de avisos."""
    ids = {n['id'] for n in d['nodes']}
    legado = {n['legacy_id']: n['id'] for n in d['nodes'] if n.get('legacy_id')}
    nos = P.get('nos') if isinstance(P.get('nos'), dict) else {}
    etapas = [e for e in (P.get('etapas') or []) if isinstance(e, dict)]
    usados = list(nos) + [i for e in etapas for i in (e.get('nos') or [])]
    troca = {}
    for k in usados:
        if k not in ids and k in legado:
            troca[k] = legado[k]
    for velho, novo in troca.items():
        if velho in nos and novo not in nos:
            nos[novo] = nos.pop(velho)
    for e in etapas:
        e['nos'] = [troca.get(i, i) for i in (e.get('nos') or [])]
    return ['a prosa usa o id antigo %s; troquei por %s' % (v, n) for v, n in troca.items()]
