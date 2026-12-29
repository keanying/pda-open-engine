"""
[INPUT]: devui ZIP 或 SQLite 文件。第二个参数为本机 PDG 存储目录。
[OUTPUT]: 仅在没有元数据库的空工作区生成 seed.json。排除浏览器草稿、历史、凭证与程序包文件。
[POS]: 仅用于新存储目录。运行平台无需 Python 或原案例服务。
[PROTOCOL]: Update this header on change, then check AGENTS.md
"""
import argparse
import json
import re
import sqlite3
import tempfile
import zipfile
from contextlib import closing
from pathlib import Path


def export(db):
    def rows(table, where='', *args):
        for row in db.execute('SELECT * FROM ' + table + ' ' + where, args):
            yield dict(row)

    def extend(row, **fields):
        return {**json.loads(row.get('extra_json') or '{}'), **fields}

    project = next(rows('project', '''where id = (
        select project_id from task group by project_id order by count(*) desc limit 1
    )'''))

    def entries(table):
        return rows(table, 'where project_id=? order by sort_no', project['id'])

    folders = [extend(r, id=r['id'], name=r['name'], parentId=r['parent_id'])
               for r in entries('folder')]
    tasks = [extend(r, id=r['id'], name=r['name'], table=r['table_name'], layer=r['layer'],
                    folderId=r['folder_id'], type=r['type'], engine=r['engine'], mode=r['mode'],
                    code=r['code'], jar=json.loads(r['jar_json'] or '{}')) for r in entries('task')]
    flows = {r['id']: extend(r, id=r['id'], name=r['name'], folderId=r['folder_id'],
                             nodes=[], edges=[], groups=[]) for r in entries('flow')}
    for r in entries('flow_node'):
        flows[r['flow_id']]['nodes'].append(extend(r, taskId=r['task_id'], x=r['x'], y=r['y']))
    for r in entries('flow_edge'):
        flows[r['flow_id']]['edges'].append([r['from_task'], r['to_task']])
    for r in entries('flow_group'):
        flows[r['flow_id']]['groups'].append(extend(r, id=r['id'], name=r['name'],
            ids=json.loads(r['ids_json']), collapsed=bool(r['collapsed'])))
    ops = next(rows('kv', 'where key=?', 'dataflow-project-ops:' + project['id']), {})
    schedules = json.loads(ops.get('value') or '{}').get('schedules', [])
    doc = dict(folders=folders, tasks=tasks, flows=list(flows.values()))
    sample = dict(id=project['id'], name=project['name'], description=project['description'],
        owner=project['owner'], createdAt=project['created_at'], updatedAt=project['created_at'],
        revision=1, taskCount=len(tasks), flowCount=len(flows), workspace=doc,
        ops=dict(schedules=schedules, instances=[], baselines=[]), queries={})
    tables = {}
    for r in rows('dw_table'):
        tables[r['name']] = {**json.loads(r.pop('info_json')), **r, 'columns': []}
    for r in rows('dw_column', 'order by table_name,seq'):
        for key in ['refs', 'downs']:
            r[key] = json.loads(r.pop(key + '_json') or '[]')
        tables[r.pop('table_name')]['columns'].append(r)
    nodes = {}
    for r in rows('dw_node'):
        nodes[r['id']] = {**json.loads(r.pop('info_json')), **r}
    schedules_meta = {}
    for r in rows('dw_flow'):
        schedules_meta[r['id']] = {**json.loads(r.pop('info_json')), **r}
    rules = list(rows('dw_rule', 'order by id'))
    print(len(tasks), 'tasks', len(flows), 'flows', len(tables), 'tables', len(rules), 'rules')
    return dict(project=sample, metadata=dict(tables=tables, nodes=nodes, flows=schedules_meta, rules=rules))


def read_sample(path):
    if zipfile.is_zipfile(path):
        with zipfile.ZipFile(path) as archive, tempfile.TemporaryDirectory() as directory:
            names = [n for n in archive.namelist() if n.split('/')[-2:] == ['data', 'devui.db']]
            if len(names) != 1 or archive.getinfo(names[0]).file_size > 256 * 1024 ** 2:
                raise ValueError('ZIP 应只包含一个 data/devui.db，且数据库不超过 256 MiB')
            source = Path(directory) / 'devui.db'
            source.write_bytes(archive.read(names[0]))
            return read_database(source)
    return read_database(path)


def read_database(path):
    uri = path.resolve().as_uri() + '?mode=ro&immutable=1'
    with closing(sqlite3.connect(uri, uri=True)) as conn:
        conn.row_factory = sqlite3.Row
        conn.execute('PRAGMA trusted_schema=OFF')
        return export(conn)


def main():
    parser = argparse.ArgumentParser(description='导入开发案例到本机 PDG 目录')
    parser.add_argument('source', type=Path, help='devui.zip 或 devui.db')
    parser.add_argument('storage', type=Path, help='config.yaml 中的 services.pdg.storage 目录')
    args = parser.parse_args()
    output = args.storage / 'seed.json'
    if any((args.storage / name).exists() for name in ('seed.json', 'projects.json', 'metadata.db')):
        parser.error('已有项目或案例，请为新案例选择空的存储目录')
    sample = read_sample(args.source)
    text = json.dumps(sample, ensure_ascii=False, separators=(',', ':'))
    text = re.sub(r'\b(?:[0-9]+\.){3}[0-9]+\b', '192.0.2.1', text)
    args.storage.mkdir(mode=0o700, parents=True, exist_ok=True)
    with output.open('x', encoding='utf8') as dest:
        dest.write(text)


if __name__ == '__main__':
    main()
