// SPDX-License-Identifier: MIT

const MAX_RIGHE = 1000;

/** Toglie le righe più vecchie: una console che resta aperta per ore non deve crescere senza limite. */
export function limitaRighe(con: HTMLElement): void {
  while (con.childElementCount > MAX_RIGHE && con.firstElementChild) con.firstElementChild.remove();
}
