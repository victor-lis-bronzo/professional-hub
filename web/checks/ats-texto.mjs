// Confere o que se espera ler no PDF do currículo (sem navegador). Dados inventados.
import assert from 'node:assert/strict'
import { expected, squash } from '../src/atsText.ts'

const cv = { name: 'Maria Exemplo Silva', skills: [{ category: 'Linguagens', items: ['Go', 'TypeScript'] }, 'Kubernetes'] }
assert.deepEqual(expected(cv), ['Maria Exemplo Silva', 'Kubernetes', 'Go', 'TypeScript'])
console.log('ok    habilidades soltas vêm antes das categorias, como no modelo')

assert.equal(squash('Type\u200bScr\u00adipt \u200dNode-js'), 'typescriptnodejs')
console.log('ok    caractere invisível não conta como diferença')
