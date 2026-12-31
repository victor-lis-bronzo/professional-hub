import { useState } from 'react'
import { call, downloadFile, upload, type FileItem } from './api'
import { Failure, Icon, ask } from './ui'

// Arquivos de uma empresa ou candidatura. `base` é o caminho da API do pai
// (ex.: /companies/ID). Limite e tipos são validados no servidor; a mensagem de
// falha vem de lá.
export function Files({ base, files, onChange }: { base: string; files: FileItem[]; onChange: () => void }) {
  const [error, setError] = useState('')
  const [label, setLabel] = useState('')
  const company = base.startsWith('/companies')
  const run = (p: Promise<unknown>) => p.then(() => { setError(''); onChange() }).catch((e: Error) => setError(e.message))
  async function remove(f: FileItem) {
    if (await ask({ title: 'Apagar este anexo?', body: `${f.label || f.filename} vai para a lixeira.`, confirm: 'Apagar anexo', danger: true })) run(call('DELETE', `/attachments/${f.id}`))
  }
  return (
    <section>
      <h2>Anexos{company && ' da empresa'}</h2>
      <Failure text={error} />
      <ul className="links">
        {files.map((f) => (
          <li key={f.id}>
            <span><button className="link" onClick={() => run(downloadFile(f))}>{f.label || f.filename}</button>
              <small>{f.filename}, {(f.size_bytes / 1024).toLocaleString('pt-BR', { maximumFractionDigits: 1 })} KB, {f.origin === 'agente' ? 'do Claude' : 'seu'}</small></span>
            <button className="ghost red icon" aria-label={`Apagar o anexo ${f.label || f.filename}`} onClick={() => remove(f)}><Icon name="trash" /></button>
          </li>
        ))}
        {files.length === 0 && <li className="none">Nenhum anexo.</li>}
      </ul>
      <details className="more">
        <summary>Anexar arquivo</summary>
        <div className="form">
          <p className="help">{company
            ? 'Prints, anotações e material de pesquisa sobre a empresa.'
            : <>Print do anúncio, carta de apresentação, e-mail enviado, teste. O PDF do currículo <b>não</b> fica aqui: ele é gerado na hora, em Currículo.</>} Até 10 MB: pdf, png, jpg, txt, md.</p>
          <label className="f">Descrição do anexo <input value={label} onChange={(e) => setLabel(e.target.value)} /></label>
          <input type="file" aria-label="Escolher arquivo para anexar" accept=".pdf,.png,.jpg,.jpeg,.txt,.md" onChange={(e) => {
            const f = e.target.files?.[0]
            e.target.value = ''
            if (f) run(upload(`${base}/files`, f, label).then(() => setLabel('')))
          }} />
        </div>
      </details>
    </section>
  )
}
