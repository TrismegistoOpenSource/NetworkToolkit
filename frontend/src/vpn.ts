// SPDX-License-Identifier: MIT

// ============================================================
//  Toolkit Tailscale e OpenVPN (solo Linux)
// ============================================================
// La GUI non reimplementa nulla: ogni tasto chiede al backend di lanciare i
// normali comandi da terminale, e la console mostra la riga di comando esatta
// e il suo output in diretta (evento vpn:console). I LED leggono lo stato con
// comandi leggeri SOLO mentre il toolkit è visibile: il controllo periodico si
// ferma uscendo dal toolkit e, ovviamente, chiudendo la finestra.

import {
  VPNToolkits,
  TailscaleState,
  TailscaleService,
  TailscaleConnection,
  OpenVPNState,
  OpenVPNTunnel,
  OpenVPNSearchPrivileged,
  PublicIP,
  OpenURL,
} from '../wailsjs/go/main/App';
import { EventsOn, ClipboardSetText } from '../wailsjs/runtime';
import { limitaRighe } from './console';
import { t } from './i18n';

// --- Tipi (specchio del JSON di internal/vpn) ---
interface UnitState { unit: string; active: string; enabled: string; }
interface Peer { name: string; dnsName: string; os: string; ips: string[]; online: boolean; self: boolean; }
interface TSState {
  supported: boolean; installed: boolean; hasPkexec: boolean;
  installHint: string; message: string;
  service: UnitState; backend: string; authUrl: string;
  health: string[] | null; peers: Peer[] | null; upPending: boolean;
}
interface Tunnel { name: string; unit: string; legacy: boolean; active: string; enabled: string; }
interface OVState {
  supported: boolean; installed: boolean; hasPkexec: boolean;
  installHint: string; message: string;
  tunnels: Tunnel[] | null; notes: string[] | null;
  unreadable: boolean; searchedRoot: boolean;
}
interface ActionResult { ok: boolean; message: string; pending: boolean; authUrl: string; ipBefore: string; ipAfter: string; }
interface ConsoleLine { toolkit: string; time: string; stream: string; text: string; }

const POLL_MS = 4000;
const byId = (id: string) => document.getElementById(id) as HTMLElement;
const btn = (id: string) => document.getElementById(id) as HTMLButtonElement;

// ------------------------------------------------------------
//  Console
// ------------------------------------------------------------
const URL_RE = /https:\/\/[^\s"'<>]+/g;

function appendConsole(consoleId: string, l: ConsoleLine): void {
  const con = byId(consoleId);
  const row = document.createElement('span');
  const stamp = document.createElement('span');
  stamp.className = 't';
  stamp.textContent = l.time + '  ';
  row.appendChild(stamp);

  const body = document.createElement('span');
  body.className = l.stream === 'err' ? 'serr' : l.stream;
  const text = l.stream === 'cmd' ? '$ ' + l.text : l.text;
  // Gli indirizzi https diventano link: è così che si apre la pagina di
  // login che stampa `tailscale up`. Il testo si inserisce sempre come
  // testo, mai come HTML.
  let last = 0;
  for (const m of text.matchAll(URL_RE)) {
    const url = m[0].replace(/[.,;)]+$/, '');
    const at = m.index ?? 0;
    body.appendChild(document.createTextNode(text.slice(last, at)));
    const a = document.createElement('a');
    a.textContent = url;
    a.title = t('Apri nel browser', 'Open in browser', 'Abrir en el navegador');
    a.addEventListener('click', () => { void openURL(url); });
    body.appendChild(a);
    last = at + url.length;
  }
  body.appendChild(document.createTextNode(text.slice(last) + '\n'));
  row.appendChild(body);

  const atBottom = con.scrollHeight - con.scrollTop - con.clientHeight < 30;
  con.appendChild(row);
  limitaRighe(con);
  if (atBottom) con.scrollTop = con.scrollHeight;
}

async function openURL(url: string): Promise<void> {
  try { await OpenURL(url); } catch (e) { toastFn(t('Indirizzo non apribile: ', 'Cannot open the address: ', 'No se puede abrir la dirección: ') + String(e), 'err'); }
}

function wireConsoleButtons(): void {
  for (const b of Array.from(document.querySelectorAll('[data-copy-console]')) as HTMLElement[]) {
    b.addEventListener('click', async () => {
      const text = byId(b.dataset.copyConsole as string).textContent || '';
      try {
        await ClipboardSetText(text);
        toastFn(t('Console copiata', 'Console copied', 'Consola copiada'), 'ok');
      } catch {
        toastFn(t('Copia non riuscita', 'Copy failed', 'No se pudo copiar'), 'err');
      }
    });
  }
  for (const b of Array.from(document.querySelectorAll('[data-clear-console]')) as HTMLElement[]) {
    b.addEventListener('click', () => { byId(b.dataset.clearConsole as string).innerHTML = ''; });
  }
}

// ------------------------------------------------------------
//  Elementi comuni
// ------------------------------------------------------------
type Toast = (msg: string, kind: 'ok' | 'err') => void;
let toastFn: Toast = () => {};

/** LED come quelli delle schede di rete: verde attivo, ambra in transizione,
 *  rosso guasto, grigio spento o assente. */
function setLed(id: string, kind: '' | 'active' | 'spoofed' | 'down' | 'fail'): void {
  byId(id).className = 'led' + (kind ? ' ' + kind : '');
}

function unitLed(active: string): '' | 'active' | 'spoofed' | 'down' | 'fail' {
  switch (active) {
    case 'active': return 'active';
    case 'activating': case 'deactivating': case 'reloading': return 'spoofed';
    case 'failed': return 'fail';
    case 'inactive': return 'down';
    default: return '';
  }
}

function activeText(a: string): string {
  switch (a) {
    case 'active': return t('attivo', 'running', 'activo');
    case 'inactive': return t('fermo', 'stopped', 'detenido');
    case 'failed': return t('in errore', 'failed', 'con error');
    case 'activating': return t('in avvio', 'starting', 'iniciando');
    case 'deactivating': return t('in arresto', 'stopping', 'deteniéndose');
    case 'reloading': return t('in ricarica', 'reloading', 'recargando');
    case 'unknown': return t('stato sconosciuto', 'unknown state', 'estado desconocido');
    default: return a;
  }
}
function enabledText(e: string): string {
  switch (e) {
    case 'enabled': return t('parte all\'avvio', 'starts at boot', 'se inicia con el sistema');
    case 'disabled': return t('non parte all\'avvio', 'does not start at boot', 'no se inicia con el sistema');
    case 'static': return t('statico', 'static', 'estático');
    case 'masked': return t('mascherato', 'masked', 'enmascarado');
    case 'not-found': return t('non installato', 'not installed', 'no instalado');
    case 'unknown': return '';
    default: return e;
  }
}

function setSwitch(id: string, checked: boolean, enabled: boolean): void {
  const b = btn(id);
  b.setAttribute('aria-checked', checked ? 'true' : 'false');
  b.disabled = !enabled;
}

function showNotice(prefix: string, text: string, cmd: string): void {
  const box = byId(prefix + '-notice');
  box.hidden = !text;
  byId(prefix + '-notice-text').textContent = text;
  byId(prefix + '-notice-cmd-wrap').hidden = !cmd;
  byId(prefix + '-notice-cmd').textContent = cmd;
}

function wireNoticeCopy(prefix: string): void {
  btn(prefix + '-notice-copy').addEventListener('click', async () => {
    try {
      await ClipboardSetText(byId(prefix + '-notice-cmd').textContent || '');
      toastFn(t('Comando copiato', 'Command copied', 'Comando copiado'), 'ok');
    } catch { toastFn(t('Copia non riuscita', 'Copy failed', 'No se pudo copiar'), 'err'); }
  });
}

function asResult(r: unknown): ActionResult {
  return (r || { ok: false, message: t('nessuna risposta', 'no answer', 'sin respuesta') }) as ActionResult;
}

// ------------------------------------------------------------
//  Tailscale
// ------------------------------------------------------------
let ts: TSState | null = null;
let tsBusy = false;

type Led = '' | 'active' | 'spoofed' | 'down' | 'fail';
function backendState(b: string): [string, Led] {
  switch (b) {
    case 'Running': return [t('connesso', 'connected', 'conectado'), 'active'];
    case 'Starting': return [t('in connessione…', 'connecting…', 'conectando…'), 'spoofed'];
    case 'NeedsLogin': return [t('serve il login', 'login needed', 'falta iniciar sesión'), 'spoofed'];
    case 'NeedsMachineAuth': return [t('in attesa dell\'approvazione dell\'amministratore', 'waiting for the administrator to approve', 'esperando la aprobación del administrador'), 'spoofed'];
    case 'Stopped': return [t('disconnesso', 'disconnected', 'desconectado'), 'down'];
    case 'NoState': return [t('in avvio…', 'starting…', 'iniciando…'), 'spoofed'];
    default: return [b || '—', ''];
  }
}

function renderTailscale(): void {
  const s = ts;
  if (!s) return;
  const usable = s.supported && s.installed;
  showNotice('ts', s.message, s.installHint);

  // Servizio
  if (!usable) {
    setLed('ts-svc-led', '');
    byId('ts-svc-state').textContent = s.supported ? t('non installato', 'not installed', 'no instalado') : t('non supportato', 'not supported', 'no compatible');
  } else {
    setLed('ts-svc-led', unitLed(s.service.active));
    const en = enabledText(s.service.enabled);
    byId('ts-svc-state').textContent = activeText(s.service.active) + (en ? ' · ' + en : '');
  }
  const canSvc = usable && s.hasPkexec && !tsBusy;
  btn('ts-svc-start').disabled = !canSvc || s.service.active === 'active';
  btn('ts-svc-stop').disabled = !canSvc || s.service.active !== 'active';
  setSwitch('ts-svc-boot', s.service.enabled === 'enabled',
    canSvc && (s.service.enabled === 'enabled' || s.service.enabled === 'disabled'));

  // Connessione
  const running = usable && s.service.active === 'active';
  const [label, led] = backendState(s.backend);
  if (!usable) {
    setLed('ts-conn-led', '');
    byId('ts-conn-state').textContent = '—';
  } else if (!running) {
    setLed('ts-conn-led', '');
    byId('ts-conn-state').textContent = t('servizio fermo', 'service stopped', 'servicio detenido');
  } else {
    setLed('ts-conn-led', led);
    byId('ts-conn-state').textContent = label + (s.upPending ? t(' · login in attesa', ' · waiting for login', ' · esperando el inicio de sesión') : '');
  }
  btn('ts-up').disabled = !running || tsBusy || s.backend === 'Running';
  btn('ts-down').disabled = !running || tsBusy || s.backend === 'Stopped';
  const login = btn('ts-login');
  login.hidden = !(running && s.authUrl && s.backend !== 'Running');
  login.dataset.url = s.authUrl || '';

  const health = byId('ts-health');
  health.innerHTML = '';
  for (const h of (running ? s.health || [] : [])) {
    const li = document.createElement('li');
    li.textContent = h;
    health.appendChild(li);
  }

  // Macchine della rete
  const ul = byId('ts-peers');
  ul.innerHTML = '';
  const peers = running ? s.peers || [] : [];
  ul.dataset.empty = !usable ? t('Tailscale non è installato.', 'Tailscale is not installed.', 'Tailscale no está instalado.')
    : !running ? t('Il servizio è fermo.', 'The service is stopped.', 'El servicio está detenido.')
      : s.backend !== 'Running' ? t('Connettiti per vedere le macchine della rete.', 'Connect to see the machines in the network.', 'Conéctate para ver las máquinas de la red.')
        : t('Nessuna altra macchina nella rete.', 'No other machine in the network.', 'No hay otras máquinas en la red.');
  for (const p of peers) {
    const li = document.createElement('li');
    li.className = 'peer';
    const l = document.createElement('span');
    l.className = 'led ' + (p.online ? 'active' : 'down');
    const name = document.createElement('span');
    name.className = 'peer-name';
    name.textContent = p.name;
    name.title = p.dnsName || p.name;
    if (p.self) {
      const b = document.createElement('span');
      b.className = 'badge active';
      b.textContent = t('questo computer', 'this computer', 'este equipo');
      name.appendChild(b);
    }
    const ips = document.createElement('span');
    ips.className = 'peer-ips';
    ips.textContent = (p.ips || []).join('  ');
    ips.title = (p.ips || []).join('\n');
    const os = document.createElement('span');
    os.className = 'peer-os';
    os.textContent = (p.os || '') + (p.online ? '' : t(' · offline', ' · offline', ' · sin conexión'));
    li.append(l, name, ips, os);
    ul.appendChild(li);
  }
  const online = peers.filter((p) => p.online && !p.self).length;
  const others = peers.filter((p) => !p.self).length;
  byId('ts-peers-count').textContent = others ? t(`${online} in linea su ${others}`, `${online} online of ${others}`, `${online} en línea de ${others}`) : '';
}

async function refreshTailscale(): Promise<void> {
  try {
    ts = (await TailscaleState()) as unknown as TSState;
  } catch (e) {
    ts = null;
    showNotice('ts', t('Stato non leggibile: ', 'Cannot read the state: ', 'No se puede leer el estado: ') + String(e), '');
    return;
  }
  renderTailscale();
}

async function tsAction(label: string, fn: () => Promise<unknown>): Promise<void> {
  if (tsBusy) return;
  tsBusy = true;
  renderTailscale();
  let res: ActionResult;
  try {
    res = asResult(await fn());
  } catch (e) {
    res = { ok: false, message: String(e), pending: false, authUrl: '', ipBefore: '', ipAfter: '' };
  }
  tsBusy = false;
  if (res.pending) toastFn(t('Serve il login: apri la pagina indicata', 'Login needed: open the page shown', 'Falta iniciar sesión: abre la página indicada'), 'ok');
  else toastFn(label + (res.ok ? t(': fatto', ': done', ': hecho') : ': ' + res.message), res.ok ? 'ok' : 'err');
  await refreshTailscale();
}

function wireTailscale(): void {
  btn('ts-svc-start').addEventListener('click', () => tsAction(t('Avvio del servizio', 'Starting the service', 'Inicio del servicio'), () => TailscaleService('start')));
  btn('ts-svc-stop').addEventListener('click', () => tsAction(t('Arresto del servizio', 'Stopping the service', 'Parada del servicio'), () => TailscaleService('stop')));
  btn('ts-svc-boot').addEventListener('click', () => {
    const on = btn('ts-svc-boot').getAttribute('aria-checked') === 'true';
    void tsAction(t('Avvio automatico', 'Start at boot', 'Inicio automático'), () => TailscaleService(on ? 'disable' : 'enable'));
  });
  btn('ts-up').addEventListener('click', () => tsAction(t('Connessione', 'Connecting', 'Conexión'), () => TailscaleConnection('up')));
  btn('ts-down').addEventListener('click', () => tsAction(t('Disconnessione', 'Disconnecting', 'Desconexión'), () => TailscaleConnection('down')));
  btn('ts-login').addEventListener('click', () => {
    const url = btn('ts-login').dataset.url;
    if (url) void openURL(url);
  });
  wireNoticeCopy('ts');
}

// ------------------------------------------------------------
//  OpenVPN
// ------------------------------------------------------------
let ov: OVState | null = null;
let ovBusy = false;
let ovSelected = ''; // unità scelta nel menu

function currentTunnel(): Tunnel | null {
  const list = ov?.tunnels || [];
  return list.find((x) => x.unit === ovSelected) || list[0] || null;
}

function renderPicker(list: Tunnel[]): void {
  const box = byId('ov-picker');
  // Il menu non si ridisegna a ogni controllo dei LED: si chiuderebbe in mano
  // all'utente. Si rifà solo se cambia l'elenco o i segni "all'avvio".
  const key = list.map((x) => x.unit + ':' + x.enabled).join('|') + '#' + list.length;
  if (box.dataset.key === key) {
    const sel = box.querySelector('select') as HTMLSelectElement | null;
    if (sel) sel.disabled = ovBusy;
    return;
  }
  box.dataset.key = key;
  box.innerHTML = '';
  if (list.length === 0) {
    const p = document.createElement('p');
    p.className = 'tunnel-empty';
    p.innerHTML = t(
      'Nessun tunnel. Copia il file del provider in <code>/etc/openvpn/client/</code> con estensione <code>.conf</code>, per esempio:<br>',
      'No tunnel yet. Copy the provider file into <code>/etc/openvpn/client/</code> with the <code>.conf</code> extension, for example:<br>',
      'Aún no hay túneles. Copia el archivo del proveedor en <code>/etc/openvpn/client/</code> con la extensión <code>.conf</code>, por ejemplo:<br>') +
      '<code>sudo cp office.ovpn /etc/openvpn/client/office.conf</code><br>' +
      t('poi premi Aggiorna.', 'then press Refresh.', 'luego pulsa Actualizar.');
    box.appendChild(p);
    return;
  }
  if (list.length === 1) {
    const span = document.createElement('span');
    span.className = 'tunnel-name';
    span.textContent = list[0].name + (list[0].legacy ? ' (openvpn@)' : '');
    box.appendChild(span);
    return;
  }
  const sel = document.createElement('select');
  sel.className = 'tunnel-select';
  for (const x of list) {
    const o = document.createElement('option');
    o.value = x.unit;
    o.textContent = (x.enabled === 'enabled' ? '● ' : '') + x.name +
      (x.legacy ? ' (openvpn@)' : '') + (x.enabled === 'enabled' ? t(' — all\'avvio', ' — at boot', ' — al iniciar') : '');
    sel.appendChild(o);
  }
  sel.value = currentTunnel()?.unit || list[0].unit;
  sel.disabled = ovBusy;
  sel.addEventListener('change', () => { ovSelected = sel.value; renderOpenVPN(); });
  box.appendChild(sel);
}

function renderOpenVPN(): void {
  const s = ov;
  if (!s) return;
  const usable = s.supported && s.installed;
  showNotice('ov', s.message, s.installHint);
  const list = usable ? s.tunnels || [] : [];
  if (!list.some((t) => t.unit === ovSelected)) ovSelected = list[0]?.unit || '';
  renderPicker(list);

  const tun = currentTunnel();
  if (!usable) {
    setLed('ov-led', '');
    byId('ov-state').textContent = s.supported ? t('OpenVPN non installato', 'OpenVPN is not installed', 'OpenVPN no está instalado') : t('non supportato', 'not supported', 'no compatible');
  } else if (!tun) {
    setLed('ov-led', '');
    byId('ov-state').textContent = t('nessun tunnel', 'no tunnel', 'ningún túnel');
  } else {
    setLed('ov-led', unitLed(tun.active));
    const en = enabledText(tun.enabled);
    byId('ov-state').textContent = (tun.active === 'active' ? t('acceso', 'on', 'encendido') : tun.active === 'inactive' ? t('spento', 'off', 'apagado')
      : activeText(tun.active)) + (en ? ' · ' + en : '');
  }
  byId('ov-unit').textContent = tun ? tun.unit : t('openvpn-client@<nome>', 'openvpn-client@<name>', 'openvpn-client@<nombre>');
  const can = usable && !!tun && s.hasPkexec && !ovBusy;
  btn('ov-start').disabled = !can || tun?.active === 'active';
  btn('ov-stop').disabled = !can || tun?.active === 'inactive';
  setSwitch('ov-boot', tun?.enabled === 'enabled', can && (tun?.enabled === 'enabled' || tun?.enabled === 'disabled'));
  btn('ov-refresh').disabled = ovBusy;
  btn('ov-ip-now').disabled = ovBusy || !s.supported;
  btn('ov-search-root').hidden = !(usable && s.unreadable && !s.searchedRoot);
  btn('ov-search-root').disabled = ovBusy || !s.hasPkexec;

  const notes = byId('ov-notes');
  notes.innerHTML = '';
  for (const n of s.notes || []) {
    const li = document.createElement('li');
    li.textContent = n;
    notes.appendChild(li);
  }
}

async function refreshOpenVPN(): Promise<void> {
  try {
    ov = (await OpenVPNState()) as unknown as OVState;
  } catch (e) {
    ov = null;
    showNotice('ov', t('Stato non leggibile: ', 'Cannot read the state: ', 'No se puede leer el estado: ') + String(e), '');
    return;
  }
  renderOpenVPN();
}

async function ovAction(label: string, fn: () => Promise<unknown>): Promise<void> {
  if (ovBusy) return;
  ovBusy = true;
  renderOpenVPN();
  let res: ActionResult;
  try {
    res = asResult(await fn());
  } catch (e) {
    res = { ok: false, message: String(e), pending: false, authUrl: '', ipBefore: '', ipAfter: '' };
  }
  ovBusy = false;
  if (res.ipBefore) byId('ov-ip-before').textContent = res.ipBefore;
  if (res.ipAfter) byId('ov-ip-after').textContent = res.ipAfter;
  toastFn(label + (res.ok ? t(': fatto', ': done', ': hecho') : ': ' + res.message), res.ok ? 'ok' : 'err');
  await refreshOpenVPN();
}

function wireOpenVPN(): void {
  const unit = () => currentTunnel()?.unit || '';
  btn('ov-start').addEventListener('click', () => {
    byId('ov-ip-before').textContent = '…';
    byId('ov-ip-after').textContent = '—';
    void ovAction(t('Accensione', 'Turning on', 'Encendido'), () => OpenVPNTunnel(unit(), 'start'));
  });
  btn('ov-stop').addEventListener('click', () => {
    byId('ov-ip-before').textContent = '…';
    byId('ov-ip-after').textContent = '—';
    void ovAction(t('Spegnimento', 'Turning off', 'Apagado'), () => OpenVPNTunnel(unit(), 'stop'));
  });
  btn('ov-boot').addEventListener('click', () => {
    const on = btn('ov-boot').getAttribute('aria-checked') === 'true';
    void ovAction(t('Avvio automatico', 'Start at boot', 'Inicio automático'), () => OpenVPNTunnel(unit(), on ? 'disable' : 'enable'));
  });
  btn('ov-refresh').addEventListener('click', () => { void refreshOpenVPN(); });
  btn('ov-search-root').addEventListener('click', () => ovAction(t('Ricerca', 'Search', 'Búsqueda'), () => OpenVPNSearchPrivileged()));
  btn('ov-ip-now').addEventListener('click', async () => {
    if (ovBusy) return;
    ovBusy = true;
    renderOpenVPN();
    try {
      const r = asResult(await PublicIP('openvpn'));
      byId('ov-ip-after').textContent = r.ok ? r.ipAfter : t('non letto', 'not read', 'no leído');
    } catch { /* l'errore è già in console */ }
    ovBusy = false;
    renderOpenVPN();
  });
  wireNoticeCopy('ov');
}

// ------------------------------------------------------------
//  Controllo periodico: solo per il toolkit visibile
// ------------------------------------------------------------
let pollTimer = 0;
let pollView = '';

async function pollOnce(view: string): Promise<void> {
  if (view === 'tailscale-view') {
    if (!tsBusy) await refreshTailscale();
  } else if (view === 'openvpn-view') {
    if (!ovBusy) await refreshOpenVPN();
  }
}

function schedule(view: string): void {
  window.clearTimeout(pollTimer);
  pollTimer = window.setTimeout(async () => {
    if (pollView !== view) return;
    // La finestra nascosta o ridotta a icona non ha bisogno dei LED.
    if (!document.hidden) await pollOnce(view);
    if (pollView === view) schedule(view);
  }, POLL_MS);
}

/** Da chiamare a ogni cambio di toolkit: avvia o ferma il controllo dei LED. */
export function vpnViewChanged(view: string): void {
  window.clearTimeout(pollTimer);
  pollView = '';
  if (view !== 'tailscale-view' && view !== 'openvpn-view') return;
  pollView = view;
  void pollOnce(view).then(() => { if (pollView === view) schedule(view); });
}

/** Mostra i toolkit se il backend li dichiara disponibili (solo Linux). */
export async function initVPN(toast: Toast): Promise<void> {
  toastFn = toast;
  let avail = { tailscale: false, openvpn: false };
  try {
    avail = (await VPNToolkits()) as unknown as typeof avail;
  } catch {
    return; // fuori da Wails (prova statica del frontend) o binding assente
  }
  byId('nav-tailscale').hidden = !avail.tailscale;
  byId('nav-openvpn').hidden = !avail.openvpn;
  if (!avail.tailscale && !avail.openvpn) return;

  wireConsoleButtons();
  if (avail.tailscale) wireTailscale();
  if (avail.openvpn) wireOpenVPN();
  // Binding Wails: la chiamata stessa può lanciare in modo sincrono
  // (PROBLEMI-NOTI.md §8bis).
  try {
    EventsOn('vpn:console', (l: ConsoleLine) => {
      if (!l) return;
      appendConsole(l.toolkit === 'tailscale' ? 'ts-console' : 'ov-console', l);
    });
  } catch { /* fuori da Wails */ }
}
