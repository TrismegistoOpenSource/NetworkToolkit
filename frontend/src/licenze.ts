// SPDX-License-Identifier: MIT

// Finestra «Licenze e avvisi legali»: si apre con un clic sul numero di versione (su macOS anche dal menu dell'app).
// I testi stanno dentro il programma: niente rete. I titoli dei gruppi e le descrizioni arrivano da Go in italiano;
// LIC_TESTI li porta nelle tre lingue (una frase sconosciuta si mostra com'è).

import { Licenze, TestoLicenza } from '../wailsjs/go/main/App';
import { EventsOn } from '../wailsjs/runtime';
import { getLang, t } from './i18n';

interface Voce { k: string; nome: string; licenza: string; gruppo: string; come: string; }
interface Gruppo { titolo: string; voci: Voce[]; }
interface Catalogo { versione: string; raccolta: boolean; gruppi: Gruppo[]; }

const LIC_TESTI: Record<string, [string, string]> = {
  'Il programma': ['The program', 'El programa'],
  'Elenchi ragionati dei componenti': ['Annotated lists of components', 'Listas comentadas de componentes'],
  'Librerie Go incorporate': ['Built-in Go libraries', 'Bibliotecas de Go incorporadas'],
  'Librerie JavaScript incorporate': ['Built-in JavaScript libraries', 'Bibliotecas de JavaScript incorporadas'],
  'Altri componenti': ['Other components', 'Otros componentes'],
  'La licenza del programma.': ['The license of the program.', 'La licencia del programa.'],
  "Cosa c'è dentro, con versione, licenza e modifiche.": ['What is inside, with version, license and changes.', 'Qué hay dentro, con versión, licencia y cambios.'],
  'Componente che accompagna il pacchetto (testo scritto a mano).': ['Component that comes with the package (hand-written text).', 'Componente que acompaña al paquete (texto escrito a mano).'],
  'Libreria Go compilata nel programma.': ['Go library compiled into the program.', 'Biblioteca de Go compilada en el programa.'],
  "Libreria JavaScript compilata nell'interfaccia.": ['JavaScript library compiled into the interface.', 'Biblioteca de JavaScript compilada en la interfaz.'],
  'vedi il testo': ['see the text', 'ver el texto'],
  'elenco ragionato': ['annotated list', 'lista comentada'],
  'avviso (NOTICE)': ['notice (NOTICE)', 'aviso (NOTICE)'],
  'elenco degli autori': ['list of authors', 'lista de autores'],
  'crediti': ['credits', 'créditos'],
  'pubblico dominio': ['public domain', 'dominio público'],
  'Apache-2.0 con eccezioni LLVM': ['Apache-2.0 with LLVM exceptions', 'Apache-2.0 con excepciones de LLVM'],
  'Go (libreria standard e runtime)': ['Go (standard library and runtime)', 'Go (biblioteca estándar y runtime)'],
};
const LIC_GO = 'Go (libreria standard e runtime)'; // il catalogo aggiunge « (PATENTS)» e simili dopo
function licT(s: string): string {
  const m = LIC_TESTI[s];
  if (m) return getLang() === 'en' ? m[0] : getLang() === 'es' ? m[1] : s;
  return s.startsWith(LIC_GO) ? licT(LIC_GO) + s.slice(LIC_GO.length) : s;
}

const el = (id: string) => document.getElementById(id) as HTMLElement;
const state = { aperti: new Set<number>(), catalogo: null as Catalogo | null };
let toastFn: (msg: string, kind: 'ok' | 'err') => void = () => {};

function disegna(): void {
  const box = el('lic-elenco');
  box.replaceChildren();
  state.catalogo!.gruppi.forEach((g, i) => {
    const gr = document.createElement('div');
    gr.className = 'lic-gruppo';
    const open = state.aperti.has(i);
    const head = document.createElement('button');
    head.type = 'button';
    head.className = 'lic-testa';
    const freccia = document.createElement('span');
    freccia.className = 'freccia';
    freccia.textContent = open ? '▼' : '▶';
    const titolo = document.createElement('span');
    titolo.textContent = licT(g.titolo);
    const conta = document.createElement('span');
    conta.className = 'conta';
    conta.textContent = String(g.voci.length);
    head.append(freccia, titolo, conta);
    head.addEventListener('click', () => {
      if (state.aperti.has(i)) state.aperti.delete(i); else state.aperti.add(i);
      disegna();
    });
    gr.appendChild(head);
    if (open) {
      for (const v of g.voci) {
        const r = document.createElement('div');
        r.className = 'lic-riga';
        r.title = licT(v.come || '');
        const nome = document.createElement('span');
        nome.className = 'nome';
        nome.textContent = licT(v.nome);
        const tipo = document.createElement('span');
        tipo.className = 'tipo';
        tipo.textContent = licT(v.licenza);
        const b = document.createElement('button');
        b.type = 'button';
        b.className = 'btn-ghost';
        b.textContent = t('Leggi', 'Read', 'Leer');
        b.addEventListener('click', () => { void leggi(v); });
        r.append(nome, tipo, b);
        gr.appendChild(r);
      }
    }
    box.appendChild(gr);
  });
}

async function leggi(v: Voce): Promise<void> {
  try {
    const testo = await TestoLicenza(v.k);
    el('lic-voce').textContent = licT(v.nome) + ' · ' + licT(v.licenza);
    el('lic-testo').textContent = testo;
    el('lic-elenco').hidden = true;
    el('lic-nota').hidden = true;
    el('lic-lettura').hidden = false;
  } catch (e) { toastFn(String(e), 'err'); }
}

function testi(): void {
  const c = state.catalogo!;
  el('lic-titolo').textContent = 'NetworkToolkit ' + c.versione + ' · ' + t('Licenze', 'Licenses', 'Licencias');
  el('lic-nota').textContent = c.raccolta
    ? t('Qui ci sono i testi di licenza di tutto ciò che sta dentro NetworkToolkit. Apri un gruppo per vedere i componenti; «Leggi» mostra il testo intero. Non serve la rete.',
      'These are the license texts of everything inside NetworkToolkit. Open a group to see its components; “Read” shows the full text. No network needed.',
      'Aquí están los textos de licencia de todo lo que hay dentro de NetworkToolkit. Abre un grupo para ver los componentes; «Leer» muestra el texto completo. No hace falta red.')
    : t('Questa copia è stata compilata a mano senza la raccolta delle licenze: ne mostra solo una parte.',
      'This copy was built by hand without the license collection: it shows only a part.',
      'Esta copia se compiló a mano sin la recopilación de licencias: muestra solo una parte.');
}

async function apri(): Promise<void> {
  try {
    state.catalogo = (await Licenze()) as unknown as Catalogo;
  } catch (e) { toastFn(String(e), 'err'); return; }
  testi();
  el('lic-nota').hidden = false;
  el('lic-elenco').hidden = false;
  el('lic-lettura').hidden = true;
  disegna();
  el('lic-modal').hidden = false;
}

function chiudi(): void { el('lic-modal').hidden = true; }

/** Collega il numero di versione, i tasti della finestra e il menu di macOS. */
export function initLicenze(toast: (msg: string, kind: 'ok' | 'err') => void): void {
  toastFn = toast;
  el('version-badge').addEventListener('click', () => { void apri(); });
  el('lic-chiudi').addEventListener('click', chiudi);
  el('lic-indietro').addEventListener('click', () => {
    el('lic-lettura').hidden = true;
    el('lic-elenco').hidden = false;
    el('lic-nota').hidden = false;
  });
  el('lic-modal').addEventListener('click', (e) => { if (e.target === el('lic-modal')) chiudi(); });
  document.addEventListener('keydown', (e) => { if (e.key === 'Escape' && !el('lic-modal').hidden) chiudi(); });
  try { EventsOn('apri-licenze', () => { void apri(); }); } catch { /* fuori da Wails */ }
}
