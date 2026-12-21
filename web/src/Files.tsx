import { useState } from 'react'
import { call, downloadFile, upload, type FileItem } from './api'

// Arquivos de uma empresa ou candidatura. `base` é o caminho da API do pai
// (ex.: /companies/ID). Limite e tipos são validados no servidor; a mensagem de
// falha vem de lá.
export function Files({ base, files, onChange }: { base: string; files: FileItem[]; onChange: () => void }) {
  const [error, setError] = useState('')
  const [label, setLabel] = useState('')
  const run = (p: Promise<unknown>) => p.then(() => { setError(''); onChange() }).catch((e: Error) => setError(e.message))
  return (
    <div>
      <h4>Arquivos</h4>
      <ul>
        {files.map((f) => (
          <li key={f.id}>
            <button onClick={() => run(downloadFile(f))}>{f.label || f.filename}</button> ({f.filename}, {(f.size_bytes / 1024).toFixed(1)} KB, origem: {f.origin})
            {' '}<button onClick={() => confirm('Apagar este arquivo? Não dá para desfazer.') && run(call('DELETE', `/attachments/${f.id}`))}>Apagar</button>
          </li>
        ))}
        {files.length === 0 && <li>Nenhum arquivo.</li>}
      </ul>
      <label>Descrição <input value={label} onChange={(e) => setLabel(e.target.value)} /></label>{' '}
      <input type="file" accept=".pdf,.png,.jpg,.jpeg,.txt,.md" onChange={(e) => {
        const f = e.target.files?.[0]
        e.target.value = ''
        if (f) run(upload(`${base}/files`, f, label).then(() => setLabel('')))
      }} />
      <small> até 10 MB: pdf, png, jpg, txt, md</small>
      {error && <p role="alert" style={{ color: 'crimson' }}>{error}</p>}
    </div>
  )
}
