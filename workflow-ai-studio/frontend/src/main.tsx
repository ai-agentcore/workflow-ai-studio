import React, { useEffect, useMemo, useRef, useState } from 'react';
import * as ReactDOM from 'react-dom';
import * as ReactDOMClient from 'react-dom/client';
import { createAlfaWidget, createEventBus } from '@alicloud/alfa-react';
import './style.css';
import FlowManager, { StudioActions } from './FlowManager';
import { api, Config, Draft, draftOf, Flow } from './api';
import './console-transport';

// Same React instance for the host and the existing ALFA micro application.
Object.assign(window, { React, ReactDOM: { ...ReactDOM, ...ReactDOMClient },
  ALIYUN_CONSOLE_CONFIG: { portalType: 'one', LANG: 'zh', LOCALE: 'zh_cn', SEC_TOKEN: '', REGIONS: [], CHANNEL_FEATURE_STATUS: {}, CHANNEL_LINKS: {}, FEATURE_STATUS: {} },
});

type WidgetUpdate = { defination?: string; environmentVariables?: { Variables?: { Name: string; Value: string; Description?: string }[] } };

function Studio({ flow, config, onDirty, actions }: { flow: Flow; config: Config; onDirty: (dirty: boolean) => void; actions: StudioActions }) {
  const [draft, setDraft] = useState(() => draftOf(flow));
  const latest = useRef(draft);
  const [status, setStatus] = useState('草稿已加载');
  const [busy, setBusy] = useState(false);
  const [showDefinition, setShowDefinition] = useState(false);
  const [moreOpen, setMoreOpen] = useState(false);
  const moreRef = useRef<HTMLDivElement>(null);
  const moreButton = useRef<HTMLButtonElement>(null);
  const [input, setInput] = useState('{"sys.query":"你好"}');
  const [output, setOutput] = useState('');
  const abort = useRef<AbortController>();
  const mounted = useRef(true);
  useEffect(() => () => { mounted.current = false; abort.current?.abort(); }, []);
  useEffect(() => {
    if (!moreOpen) return;
    const outside = (event: PointerEvent) => {
      if (!moreRef.current?.contains(event.target as Node)) setMoreOpen(false);
    };
    const escape = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setMoreOpen(false);
        moreButton.current?.focus();
      }
    };
    document.addEventListener('pointerdown', outside);
    document.addEventListener('keydown', escape);
    return () => {
      document.removeEventListener('pointerdown', outside);
      document.removeEventListener('keydown', escape);
    };
  }, [moreOpen]);
  const emitter = useMemo(() => createEventBus(), []);
  const consoleWidget = config.widgetVersion === '0.0.221';
  const pinManifest = consoleWidget || config.widgetVersion === '0.0.222';
  const Widget = useMemo(() => createAlfaWidget({ name: '@ali/alfa-cloud-fnf-widget-ai-studio', version: config.widgetVersion,
    // Pin the exact pre-release manifest: ALFA otherwise silently falls back
    // to latest when a requested version is missing from the release channel.
    ...(pinManifest ? { env: 'pre', manifest: `https://dev.g.alicdn.com/alfa/cloud-fnf-widget-module-ai-studio/${config.widgetVersion}/ali-alfa-cloud-fnf-widget-ai-studio.manifest.json` } : {}),
    sandbox: { externalsVars: ['React', 'ReactDOM', 'fetch', 'ALIYUN_CONSOLE_CONFIG'], sandBoxUrl: 'about:blank', disableFakeBody: true } }), [config.widgetVersion, pinManifest]);
  const flowData = useMemo(() => ({ Name: flow.flowName, Definition: flow.definition, Type: 'FDL-AI', ExecutionMode: 'Express', RoleArn: flow.executionRoleArn || '', Environment: { Variables: (flow.environmentConfiguration?.variables || []).map(v => ({ Name: v.name, Value: v.value, Description: v.description })) } }), [flow]);
  useEffect(() => {
    const update = (event: WidgetUpdate) => {
      if (!event.defination) return;
      const next: Draft = { ...latest.current, definition: event.defination, environmentConfiguration: event.environmentVariables ? { variables: (event.environmentVariables.Variables || []).map(v => ({ name: v.Name, value: v.Value, description: v.Description })) } : latest.current.environmentConfiguration };
      if (JSON.stringify(next) === JSON.stringify(latest.current)) return;
      latest.current = next; setDraft(next); onDirty(true); setStatus('未保存修改');
    };
    emitter.on('update', update);
    return () => { emitter.off('update', update); };
  }, [emitter, onDirty]);
  const save = async (current: boolean) => {
    setBusy(true); const snapshot = latest.current;
    try {
      await api(`/flows/${flow.flowName}/${current ? 'current' : 'draft'}`, 'PUT', snapshot);
      if (!mounted.current) return;
      const changed = latest.current !== snapshot; onDirty(changed);
      setStatus(changed ? '已保存；仍有新的修改待保存' : current ? '已保存' : '草稿已保存');
    } catch (e) { setStatus(String(e)); } finally { if (mounted.current) setBusy(false); }
  };
  const restoreDraft = async () => {
    setMoreOpen(false);
    if (!window.confirm('用当前生效的工作流恢复草稿？这会覆盖已保存的草稿和画布上未保存的修改。')) return;
    const path = `/flows/${encodeURIComponent(flow.flowName)}`;
    const before = latest.current;
    setBusy(true);
    try {
      const current = await api<Flow>(path);
      if (!mounted.current) return;
      await api(`${path}/draft`, 'PUT', draftOf(current));
      if (!mounted.current) return;
      if (latest.current !== before) {
        setStatus('草稿已恢复；画布上有新的未保存修改');
        return;
      }
      onDirty(false);
      actions.onReload();
    } catch (e) { if (mounted.current) setStatus(String(e)); } finally { if (mounted.current) setBusy(false); }
  };
  const invoke = async () => {
    let parsed: unknown; try { parsed = JSON.parse(input); } catch { setOutput('输入必须是合法 JSON'); return; }
    setBusy(true); setOutput(''); const controller = new AbortController(); abort.current = controller;
    try {
      const r = await fetch(`/api/flows/${flow.flowName}/invoke`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ input: parsed, stream: true }), signal: controller.signal });
      if (!r.ok) throw new Error(await r.text());
      const reader = r.body!.getReader(); const decoder = new TextDecoder(); let text = '';
      while (true) { const { done, value } = await reader.read(); if (done) break; text = (text + decoder.decode(value, { stream: true })).slice(-200000); if (mounted.current) setOutput(text); }
    } catch (e) { if (mounted.current) setOutput(v => v + '\n' + String(e)); } finally { if (mounted.current) setBusy(false); }
  };
  return <>
    <div className="toolbar editor-toolbar" role="group" aria-label="工作流编辑操作">
      <div className="editor-info">
        <button disabled={busy} onClick={actions.onBack} aria-label="返回工作流列表">← 返回</button>
        <strong title={flow.flowName}>{flow.flowName}</strong>
        <span className="status" role="status">{status}</span>
      </div>
      <div className="editor-actions">
        <button disabled={busy} onClick={() => save(false)}>保存草稿</button>
        <button className="primary" disabled={busy} onClick={() => save(true)}>保存</button>
        <div className="editor-more" ref={moreRef} onBlur={event => {
          if (!event.currentTarget.contains(event.relatedTarget as Node | null)) setMoreOpen(false);
        }}>
          <button ref={moreButton} className="editor-more-trigger" aria-label="更多操作" aria-expanded={moreOpen} aria-controls="editor-more-actions" onClick={() => setMoreOpen(open => !open)}>⋯</button>
          {moreOpen && <div id="editor-more-actions" className="editor-more-menu" role="group" aria-label="更多操作选项">
            <button disabled={busy} onClick={() => { setMoreOpen(false); actions.onReload(); }}>重新加载草稿</button>
            <button disabled={busy} onClick={restoreDraft}>从当前定义恢复草稿</button>
            <button onClick={() => { setShowDefinition(show => !show); setMoreOpen(false); moreButton.current?.focus(); }}>{showDefinition ? '收起 DSL' : '查看 DSL'}</button>
          </div>}
        </div>
      </div>
    </div>
    <div className="canvas"><Widget regionId={config.region} fcaiRegion={config.region} flowData={flowData} flowName={flow.flowName} window={window} isPreview={false} isExecutionDetail={false} roleArn={flow.executionRoleArn || ''} userId="local-sdk-lab" zIndexBase={100} inFnf={true} inAgentRun={!consoleWidget} emitter={emitter} funagentApiBase={location.origin + '/api'} /></div>
    {showDefinition && <pre className="definition" aria-label="画布 DSL">{draft.definition}</pre>}
    <details className="invoke" open>
      <summary>执行工作流</summary>
      <p className="field-help">执行已保存的工作流。草稿修改需点击“保存”后才会生效。</p>
      <div className="invoke-grid">
        <div>
          <label htmlFor="input">执行输入（JSON）</label>
          <textarea id="input" value={input} onChange={e => setInput(e.target.value)} />
          <button className="primary" disabled={busy} onClick={invoke}>开始执行</button> <button disabled={!busy} onClick={() => abort.current?.abort()}>停止接收</button>
          <p className="field-help">停止接收不会终止工作流。</p>
        </div>
        <div>
          <label htmlFor="execution-output">执行输出</label>
          <textarea id="execution-output" className="execution-output" readOnly spellCheck={false} value={output} placeholder="执行后将在此显示输出，最多保留最近 20 万字符。" />
        </div>
      </div>
    </details>
  </>;
}

ReactDOMClient.createRoot(document.getElementById('root')!).render(<FlowManager renderStudio={(flow, config, onDirty, actions) => <Studio flow={flow} config={config} onDirty={onDirty} actions={actions} />} />);
