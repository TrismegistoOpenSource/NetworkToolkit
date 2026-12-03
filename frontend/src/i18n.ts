// SPDX-License-Identifier: MIT

// Lingua dell'interfaccia: italiano, inglese, spagnolo. I testi nel codice si scrivono t('it', 'en', 'es');
// i testi dell'HTML restano in italiano e portano data-en / data-es (anche data-title-en / data-title-es per i suggerimenti).
// La scelta si ricorda in localStorage e, per i messaggi del programma, nel file di lingua del backend.

export type Lang = 'it' | 'en' | 'es';
export const LANGS: Lang[] = ['it', 'en', 'es'];

export function validLang(x: unknown): Lang {
  return x === 'en' || x === 'es' ? x : 'it';
}

let lang: Lang = 'it';
try { lang = validLang(localStorage.getItem('lang')); } catch { /* modo privato: italiano */ }

export const getLang = (): Lang => lang;

/** Il testo nella lingua in uso. */
export function t(it: string, en: string, es: string): string {
  return lang === 'en' ? en : lang === 'es' ? es : it;
}

export function saveLang(l: Lang): void {
  lang = l;
  try { localStorage.setItem('lang', l); } catch { /* modo privato */ }
}

/** Mette nell'HTML i testi della lingua in uso. L'originale italiano si tiene in data-it. */
export function applyLang(): void {
  document.documentElement.lang = lang;
  for (const el of Array.from(document.querySelectorAll<HTMLElement>('[data-en]'))) {
    if (el.dataset.it === undefined) el.dataset.it = el.textContent || '';
    el.textContent = lang === 'en' ? el.dataset.en! : lang === 'es' ? (el.dataset.es || el.dataset.en!) : el.dataset.it;
  }
  for (const el of Array.from(document.querySelectorAll<HTMLElement>('[data-title-en]'))) {
    if (el.dataset.titleIt === undefined) el.dataset.titleIt = el.getAttribute('title') || '';
    el.title = lang === 'en' ? el.dataset.titleEn! : lang === 'es' ? (el.dataset.titleEs || el.dataset.titleEn!) : el.dataset.titleIt;
  }
}
