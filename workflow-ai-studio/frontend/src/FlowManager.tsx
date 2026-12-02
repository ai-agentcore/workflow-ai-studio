import React, { useEffect, useRef, useState } from 'react';
import { api, Config, displayTime, Flow, initialDefinition } from './api';

type FlowPage = 'detail' | 'settings' | 'edit';
type Route = { kind: 'list' | 'create' } | { kind: FlowPage; name: string };
type View = { kind: 'list' } | { kind: 'create'; config: Config } | { kind: 'loading' } | { kind: FlowPage; flow: Flow; revision: number };
type Creation = { flowName: string; description: string; executionRoleArn?: string };
export type StudioActions = { onBack: () => void; onReload: () => void };

function routeHash(route: Route) {
  if (route.kind === 'list') return '#/workflows';
  if (route.kind === 'create') return '#/workflows/new';
  return `#/workflows/${encodeURIComponent('name' in route ? route.name : '')}/${route.kind === 'detail' ? 'details' : route.kind === 'edit' ? 'editor' : 'settings'}`;
}
function parseRoute(hash: string): Route {
  if (hash === '#/workflows/new') return { kind: 'create' };
  const match = /^#\/workflows\/([^/]+)\/(details|settings|editor)$/.exec(hash);
  if (match) {
    try { return { kind: match[2] === 'details' ? 'detail' : match[2] === 'editor' ? 'edit' : 'settings', name: decodeURIComponent(match[1]) }; } catch { /* malformed URL goes to list */ }
  }
  return { kind: 'list' };
}

function CreateForm({ config, busy, onCreate, onCancel }: { config: Config; busy: boolean; onCreate: (form: Creation) => Promise<void>; onCancel: () => void }) {
  const [form, setForm] = useState<Creation>({ flowName: '', description: '' });
  return <section className="manager-panel form-panel">
    <div className="panel-heading"><h2>新建工作流</h2></div>
    <form onSubmit={e => { e.preventDefault(); void onCreate(form); }}>
      <label htmlFor="flow-name">工作流名称 <span className="required">*</span></label>
      <input id="flow-name" required autoFocus maxLength={128} pattern="[A-Za-z_][A-Za-z0-9_-]*" placeholder="例如 order_processing" value={form.flowName} disabled={busy} onChange={e => setForm({ ...form, flowName: e.target.value })} />
      <p className="field-help">以字母或下划线开头，可包含字母、数字、下划线和短横线。创建后名称不可修改。</p>
      <label htmlFor="flow-description">描述</label>
      <textarea id="flow-description" maxLength={1024} rows={3} placeholder="说明这个工作流的用途" value={form.description} disabled={busy} onChange={e => setForm({ ...form, description: e.target.value })} />
      <label htmlFor="flow-role">执行角色 ARN</label>
      <input id="flow-role" placeholder="acs:ram::账号ID:role/角色名称" value={form.executionRoleArn ?? config.executionRoleArn} disabled={busy} onChange={e => setForm({ ...form, executionRoleArn: e.target.value })} />
      <p className="field-help">{config.executionRoleWarning || '用于授权工作流在执行时访问云服务。'}</p>
      <div className="creation-summary"><span>流程类型 <b>FDL-AI</b></span><span>执行模式 <b>Express</b></span><span>初始模板 <b>开始 → 结束</b></span></div>
      <div className="form-actions"><button type="submit" className="primary" disabled={busy}>{busy ? '创建中…' : '创建工作流'}</button><button type="button" disabled={busy} onClick={onCancel}>取消</button></div>
    </form>
  </section>;
}

function FlowDetail({ flow, busy, onSettings, onDelete }: { flow: Flow; busy: boolean; onSettings: () => void; onDelete: () => void }) {
  return <section className="manager-panel detail-panel">
    <div className="panel-heading heading-actions"><div><h2>{flow.flowName}</h2><p>当前已生效的工作流配置。</p></div><div className="row-actions"><button className="primary" disabled={busy} onClick={onSettings}>编辑</button><button className="danger" disabled={busy} onClick={onDelete}>删除工作流</button></div></div>
    <dl className="flow-properties">
      <div><dt>工作流名称</dt><dd>{flow.flowName}</dd></div>
      <div><dt>工作流 ID</dt><dd>{flow.flowId || '—'}</dd></div>
      <div><dt>流程类型</dt><dd>{flow.type || 'FDL-AI'}</dd></div>
      <div><dt>执行模式</dt><dd>{flow.executionMode || 'Express'}</dd></div>
      <div className="wide"><dt>描述</dt><dd>{flow.description || '暂无描述'}</dd></div>
      <div className="wide"><dt>执行角色 ARN</dt><dd>{flow.executionRoleArn || '未配置'}</dd></div>
      <div><dt>创建时间</dt><dd>{displayTime(flow.createdAt)}</dd></div>
      <div><dt>更新时间</dt><dd>{displayTime(flow.lastUpdatedAt)}</dd></div>
    </dl>
    <h3>环境变量</h3>
    {flow.environmentConfiguration?.variables.length ? <table className="variable-table"><thead><tr><th>名称</th><th>描述</th></tr></thead><tbody>{flow.environmentConfiguration.variables.map(v => <tr key={v.name}><td>{v.name}</td><td>{v.description || '—'}</td></tr>)}</tbody></table> : <p className="muted">未配置环境变量</p>}
    <details className="current-definition"><summary>查看当前 DSL 定义</summary><pre aria-label="当前 DSL 定义">{flow.definition}</pre></details>
  </section>;
}

function SettingsForm({ flow, busy, onSave, onCancel }: { flow: Flow; busy: boolean; onSave: (values: Pick<Creation, 'description' | 'executionRoleArn'>) => Promise<void>; onCancel: () => void }) {
  const [description,setDescription] = useState(flow.description || '');
  const [role,setRole] = useState(flow.executionRoleArn || '');
  return <section className="manager-panel form-panel">
    <div className="panel-heading"><h2>编辑</h2><p>{flow.flowName} · 工作流名称不可修改</p></div>
    <form onSubmit={e=>{e.preventDefault();void onSave({description,executionRoleArn:role});}}>
      <label htmlFor="settings-description">描述</label><textarea id="settings-description" rows={3} maxLength={1024} value={description} disabled={busy} onChange={e=>setDescription(e.target.value)} />
      <label htmlFor="settings-role">执行角色 ARN</label><input id="settings-role" value={role} disabled={busy} onChange={e=>setRole(e.target.value)} />
      <p className="field-help">保存后，现有草稿将失效，请先确认草稿中没有需要保留的修改。</p>
      <div className="form-actions"><button className="primary" type="submit" disabled={busy}>{busy?'保存中…':'保存'}</button><button type="button" disabled={busy} onClick={onCancel}>取消</button></div>
    </form>
  </section>;
}

export default function FlowManager({ renderStudio }: { renderStudio: (flow: Flow, config: Config, onDirty: (dirty: boolean) => void, actions: StudioActions) => React.ReactNode }) {
  const [config, setConfig] = useState<Config>();
  const [flows, setFlows] = useState<Flow[]>([]);
  const [view, setView] = useState<View>({ kind: 'list' });
  const [query, setQuery] = useState('');
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(true);
  const dirty = useRef(false);
  const acceptedHash = useRef(routeHash(parseRoute(location.hash)));
  const navigationID = useRef(0);

  const refresh = async () => {
    setLoading(true);
    try {
      let token = ''; const all: Flow[] = []; const seen = new Set<string>();
      do {
        const page = await api<{ flows: Flow[]; page: { nextToken?: string } }>('/flows?nextToken=' + encodeURIComponent(token));
        all.push(...page.flows); token = page.page.nextToken || '';
        if (token && seen.has(token)) throw new Error('分页数据异常，请稍后重试');
        seen.add(token);
      } while (token);
      setFlows(all);
    } finally { setLoading(false); }
  };
  const refreshList = () => refresh().catch(e => setError('列表刷新失败：' + String(e)));
  const loadRoute = async (route: Route) => {
    const id = ++navigationID.current;
    setError('');
    if (route.kind === 'list') { setView({kind:'list'}); await refreshList(); return; }
    setView({kind:'loading'});setLoading(true);
    try {
      if (route.kind === 'create') {
        const latest = await api<Config>('/config');
        if (id === navigationID.current) { setConfig(latest); setView({ kind:'create', config:latest }); }
        return;
      }
      if (!('name' in route)) return;
      const flow = await api<Flow>(`/flows/${encodeURIComponent(route.name)}${route.kind === 'edit' ? '/draft' : ''}`);
      if (id === navigationID.current) setView({kind:route.kind,flow,revision:id});
    } catch(e) { if(id === navigationID.current) setError(String(e)); }
    finally { if(id === navigationID.current) setLoading(false); }
  };
  useEffect(() => {
    if (parseRoute(location.hash).kind !== 'create') void api<Config>('/config').then(setConfig).catch(e=>setError(String(e)));
    const onRoute = () => {
      if (dirty.current && !confirm('画布有未保存的修改，确定离开吗？')) {
        history.replaceState(null,'',acceptedHash.current);return;
      }
      dirty.current=false;
      const route = parseRoute(location.hash);
      acceptedHash.current=routeHash(route);
      if (location.hash!==acceptedHash.current) history.replaceState(null,'',acceptedHash.current);
      window.scrollTo(0,0);
      void loadRoute(route);
    };
    const beforeUnload = (e:BeforeUnloadEvent) => {if(dirty.current){e.preventDefault();e.returnValue='';}};
    window.addEventListener('hashchange',onRoute);
    window.addEventListener('beforeunload',beforeUnload);
    onRoute();
    return () => {window.removeEventListener('hashchange',onRoute);window.removeEventListener('beforeunload',beforeUnload);navigationID.current++;};
  }, []);
  const navigate = (route:Route,notice='') => {
    if(dirty.current && !confirm('画布有未保存的修改，确定离开吗？')) return;
    dirty.current=false;setMessage(notice);setError('');
    const hash=routeHash(route);
    if(location.hash===hash) void loadRoute(route); else location.hash=hash;
  };
  const back = () => navigate({kind:'list'});
  const open = (name:string,kind:FlowPage) => navigate({kind,name});
  const create = async (form: Creation) => {
    setBusy(true); setError('');
    try {
      const flow = await api<Flow>('/flows', 'POST', { ...form, definition: initialDefinition(form.flowName) });
      navigate({kind:'detail',name:flow.flowName},`工作流 ${flow.flowName} 已创建`);
    } catch (e) { setError(String(e)); } finally { setBusy(false); }
  };
  const saveSettings = async (flow:Flow,values:Pick<Creation,'description'|'executionRoleArn'>) => {
    setBusy(true);setError('');
    try {
      await api(`/flows/${encodeURIComponent(flow.flowName)}`,'PATCH',values);
      navigate({kind:'detail',name:flow.flowName},'工作流基本信息已更新');
    } catch(e) {setError(String(e));} finally {setBusy(false);}
  };
  const remove = async (flow: Flow) => {
    if (!confirm(`确认删除工作流「${flow.flowName}」？删除后无法恢复。`)) return;
    setBusy(true); setError('');
    try {
      await api(`/flows/${encodeURIComponent(flow.flowName)}`, 'DELETE');
      setFlows(previous => previous.filter(item => item.flowName !== flow.flowName));
      navigate({kind:'list'},`工作流 ${flow.flowName} 已删除`);
    } catch (e) { setError(String(e)); } finally { setBusy(false); }
  };
  const keyword = query.trim().toLowerCase();
  const visible = flows.filter(f => `${f.flowName}\n${f.description || ''}`.toLowerCase().includes(keyword));

  return <main className="lab-host">
    <header><h1>工作流</h1>{config?.region && <div className="connection"><small>地域：{config.region}</small></div>}</header>
    {view.kind !== 'list' && view.kind !== 'edit' && <nav className="breadcrumbs" aria-label="页面导航"><button disabled={busy} onClick={back}>← 返回工作流列表</button><span>/</span><span>{view.kind === 'create' ? '新建工作流' : view.kind === 'loading' ? '加载中…' : `${view.flow.flowName} / ${view.kind === 'settings' ? '基本信息' : '详情'}`}</span></nav>}
    {error && <div role="alert" className="error">{error}</div>}
    {message && <div role="status" className="success">{message}</div>}
    {view.kind === 'list' && <section className="manager-panel list-panel">
      <div className="panel-heading heading-actions"><h2>全部工作流</h2><button className="primary" disabled={busy || !config} onClick={() => navigate({kind:'create'})}>＋ 新建工作流</button></div>
      <div className="list-tools"><input aria-label="搜索工作流" type="search" placeholder="搜索工作流名称或描述" value={query} onChange={e => setQuery(e.target.value)} /><span>{keyword ? `匹配 ${visible.length} 个 / ` : ''}共 {flows.length} 个工作流</span><button disabled={busy || loading} onClick={() => { setError(''); void refreshList(); }}>{loading ? '加载中…' : '刷新列表'}</button></div>
      <div className="table-scroll"><table className="flow-table"><thead><tr><th>工作流名称</th><th>描述</th><th>类型 / 执行模式</th><th>更新时间</th><th>操作</th></tr></thead><tbody>
        {visible.map(flow => <tr key={flow.flowName}><td><button className="name-link" disabled={busy} onClick={() => open(flow.flowName, 'detail')}>{flow.flowName}</button></td><td className="flow-description">{flow.description || '—'}</td><td><span className="type-tag">{flow.type || 'FDL-AI'}</span><span className="mode-label">{flow.executionMode || 'Express'}</span></td><td className="time-cell">{displayTime(flow.lastUpdatedAt)}</td><td><div className="row-actions"><button disabled={busy} onClick={() => open(flow.flowName, 'detail')}>详情</button><button disabled={busy || !config} onClick={() => open(flow.flowName,'edit')}>编辑</button><button className="danger" disabled={busy} onClick={() => remove(flow)}>删除</button></div></td></tr>)}
        {visible.length === 0 && <tr><td colSpan={5} className="table-empty">{loading ? '正在加载工作流…' : error ? '未能加载列表，请重试。' : keyword ? '没有匹配的工作流，请更换搜索关键词。' : '暂无工作流，点击“新建工作流”开始。'}</td></tr>}
      </tbody></table></div>
    </section>}
    {view.kind === 'loading' && loading && <section className="manager-panel loading-panel" role="status">正在加载工作流…</section>}
    {view.kind === 'create' && <CreateForm config={view.config} busy={busy} onCreate={create} onCancel={back} />}
    {view.kind === 'detail' && <FlowDetail flow={view.flow} busy={busy} onSettings={() => open(view.flow.flowName,'settings')} onDelete={() => remove(view.flow)} />}
    {view.kind === 'settings' && <SettingsForm key={view.flow.flowName+view.revision} flow={view.flow} busy={busy} onSave={values=>saveSettings(view.flow,values)} onCancel={()=>open(view.flow.flowName,'detail')} />}
    {view.kind === 'edit' && config && <React.Fragment key={view.flow.flowName + view.revision}>{renderStudio(view.flow, config, value => { dirty.current=value; }, { onBack: back, onReload: () => open(view.flow.flowName, 'edit') })}</React.Fragment>}
  </main>;
}
