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
      <h4>Anexos (opcional)</h4>
      <p className="help">
        {base.startsWith('/companies')
          ? 'Guarde aqui arquivos seus ligados a esta empresa: prints, anotações, material de pesquisa. '
          : 'Guarde aqui arquivos seus ligados a esta candidatura: print do anúncio, carta de apresentação, e-mail enviado, resultado de teste. '}
        O hub não envia nada, o agente não precisa deles e o PDF do currículo <b>não</b> fica aqui: ele é gerado sob demanda,
        na candidatura, em &ldquo;Currículo&rdquo;.
      </p>
      <ul className="link-list">
        {files.map((f) => (
          <li key={f.id} className="item">
            <span className="what"><button className="link" onClick={() => run(downloadFile(f))}>{f.label || f.filename}</button> <small>({f.filename}, {(f.size_bytes / 1024).toFixed(1)} KB, origem: {f.origin})</small></span>
            {' '}<button className="btn sm danger" onClick={() => confirm('Apagar este anexo? Ele vai para a lixeira.') && run(call('DELETE', `/attachments/${f.id}`))}>Apagar</button>
          </li>
        ))}
        {files.length === 0 && <li><small>Nenhum anexo.</small></li>}
      </ul>
      <div className="inline" style={{ marginTop: 10 }}>
        <label className="f">Descrição do anexo <input value={label} onChange={(e) => setLabel(e.target.value)} /></label>
        <input type="file" aria-label="Escolher arquivo para anexar" accept=".pdf,.png,.jpg,.jpeg,.txt,.md" onChange={(e) => {
          const f = e.target.files?.[0]
          e.target.value = ''
          if (f) run(upload(`${base}/files`, f, label).then(() => setLabel('')))
        }} />
      </div>
      <small>Até 10 MB: pdf, png, jpg, txt, md</small>
      {error && <div role="alert" className="alert err">{error}</div>}
    </div>
  )
}
