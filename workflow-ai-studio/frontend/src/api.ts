export type Config = { region: string; endpoint: string; executionRoleArn: string; executionRoleWarning?: string; widgetVersion: string; mock: boolean };
export type Variable = { name: string; value: string; description?: string };
export type Flow = {
  flowName: string;
  definition: string;
  description?: string;
  executionRoleArn?: string;
  environmentConfiguration?: { variables: Variable[] };
  type?: string;
  executionMode?: string;
  flowId?: string;
  createdAt?: string;
  lastUpdatedAt?: string;
};
export type Draft = { definition: string; description: string; executionRoleArn: string; environmentConfiguration: { variables: Variable[] } };
export const draftOf = (f: Flow): Draft => ({ definition: f.definition, description: f.description || '', executionRoleArn: f.executionRoleArn || '', environmentConfiguration: f.environmentConfiguration || { variables: [] } });

export async function api<T>(path: string, method = 'GET', body?: unknown): Promise<T> {
  const r = await fetch('/api' + path, { method, headers: body === undefined ? {} : { 'Content-Type': 'application/json' }, body: body === undefined ? undefined : JSON.stringify(body) });
  if (!r.ok) {
    const text = await r.text(); let message = text;
    try { message = JSON.parse(text).message || text; } catch { /* preserve a non-JSON upstream error */ }
    throw new Error(message);
  }
  return r.status === 204 ? undefined as T : r.json();
}

export const initialDefinition = (name: string) => `Type: StateMachine\nName: ${name}\nSpecVersion: v1\nStartAt: 开始\nStates:\n  - Name: 开始\n    Type: Pass\n    Next: 结束\n  - Name: 结束\n    Type: Succeed\n    End: true\n`;

export function displayTime(value?: string) {
  if (!value) return '—';
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString('zh-CN', { hour12: false });
}
