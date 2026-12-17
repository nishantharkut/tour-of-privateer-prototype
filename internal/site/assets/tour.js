// Small extras. Every page also works without JavaScript.
const root = document.documentElement
root.classList.add('js')
const read = (key) => { try { return localStorage.getItem(key) } catch { return null } }
const save = (key, value) => { try { localStorage.setItem(key, value) } catch {} }
const wait = (ms) => new Promise((done) => setTimeout(done, matchMedia('(prefers-reduced-motion: reduce)').matches ? 0 : ms))
for (const button of document.querySelectorAll('button[hidden]')) button.hidden = false

document.querySelector('#theme').addEventListener('click', () => {
  const now = root.dataset.theme || (matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light')
  root.dataset.theme = now === 'dark' ? 'light' : 'dark'
  save('tour-theme', root.dataset.theme)
})

// Remember which lessons were opened. The last entry is where the reader stopped.
const page = document.body.dataset.page
let seen = []
try { seen = JSON.parse(read('tour-seen')) || [] } catch {}
if (page) save('tour-seen', JSON.stringify(seen = [...seen.filter((p) => p !== page), page]))
for (const a of document.querySelectorAll('[data-step]')) a.classList.toggle('seen', seen.includes(a.dataset.step))
const start = document.querySelector('#start')
const last = document.querySelector(`aside [data-step="${seen.at(-1)}"]`)
if (start && last) { start.href = last.href; start.textContent = `Continue: ${last.firstChild.textContent.trim()}` }

// What you see is what you copy: the file that is open, or the command.
for (const button of document.querySelectorAll('.copy')) {
  button.addEventListener('click', async () => {
    const file = button.closest('.file')
    const text = file
      ? [...file.querySelector('.code:not([hidden])').children].map((row) => [...row.childNodes].filter((n) => n.nodeName !== 'BUTTON').map((n) => n.textContent).join('').replace('\u00a0', '')).join('\n') + '\n'
      : button.closest('.example').command
    try { await navigator.clipboard.writeText(text); button.textContent = 'Copied' } catch { button.textContent = 'Copy failed' }
    setTimeout(() => { button.textContent = 'Copy' }, 1600)
  })
}

// Fields in a file, such as the repository to scan. Every lesson shares the value.
for (const field of document.querySelectorAll('.field')) {
  const key = `tour-${field.dataset.name}`, initial = field.textContent
  field.textContent = read(key) || initial
  field.contentEditable = 'plaintext-only'
  field.spellcheck = false
  field.role = 'textbox'
  field.ariaLabel = field.dataset.name.replace('TOUR_', '').toLowerCase()
  field.addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); field.blur() } })
  field.addEventListener('input', () => save(key, field.textContent.trim()))
  field.addEventListener('blur', () => { field.textContent = field.textContent.trim() || initial; save(key, field.textContent) })
}

for (const tabs of document.querySelectorAll('.tabs')) {
  const buttons = [...tabs.children], panes = [...tabs.closest('.file').querySelectorAll('.code')]
  const open = (n) => buttons.forEach((b, k) => { b.classList.toggle('on', k === n); b.ariaPressed = k === n; panes[k].hidden = k !== n })
  buttons.forEach((b, n) => b.addEventListener('click', () => open(n)))
  open(0)
}

// Wrap long lines or scroll them sideways. The choice is kept for files and terminals separately.
for (const button of document.querySelectorAll('.wrap')) {
  const pane = button.closest('.file, .term')
  const key = `tour-wrap-${pane.classList[0]}`
  const set = (on) => { pane.classList.toggle('wrapped', on); button.ariaPressed = on }
  set((read(key) ?? (pane.classList.contains('term') ? 'on' : 'off')) === 'on')
  button.addEventListener('click', () => { const on = !pane.classList.contains('wrapped'); set(on); save(key, on ? 'on' : 'off') })
}

// Type the command, then show the recorded output line by line. Hidden text keeps its space, so nothing moves.
async function play(box, withFile) {
  const turn = box.turn = (box.turn || 0) + 1
  const current = () => box.turn === turn
  const shown = box.querySelector('.shown'), text = box.command
  const lines = [...box.querySelectorAll('.out:not(.other) span')]
  const rows = withFile ? [...box.querySelectorAll('.code > div')] : []
  const rest = document.createElement('span')
  const finish = () => { if (shown) shown.textContent = text; for (const el of [...lines, ...rows]) el.classList.remove('later') }
  box.skip = () => { box.turn++; finish() }
  for (const el of [...lines, ...rows]) el.classList.add('later')
  rest.className = 'later'
  rest.textContent = text
  shown?.replaceChildren('', rest)
  for (const row of rows) { row.classList.remove('later'); await wait(Math.min(45, 700 / rows.length)); if (!current()) return }
  if (!shown) return
  const step = Math.max(1, Math.ceil(text.length / 70)) // long scripts type faster
  for (let n = step; n < text.length; n += step) {
    shown.firstChild.data = text.slice(0, n)
    rest.textContent = text.slice(n)
    shown.classList.add('typing')
    await wait(16)
    if (!current()) return shown.classList.remove('typing')
  }
  shown.classList.remove('typing')
  shown.textContent = text
  await wait(260)
  for (const line of lines) { if (!current()) return; line.classList.remove('later'); await wait(Math.min(110, 1200 / lines.length)) }
  return current()
}

for (const box of document.querySelectorAll('.example')) {
  const $ = (selector) => box.querySelector(selector)
  const [edit, run, value, shown, out] = ['.edit', '.run', '.value', '.shown', '.out'].map($)
  box.command = shown?.textContent
  const recorded = [out?.innerHTML, $('.other')?.innerHTML]
  const label = edit?.textContent
  const fails = !recorded[0]?.includes('class="bad"') && recorded[1]?.includes('class="bad"')
  let file = 0, played = 0
  play(box, true)
  box.addEventListener('click', (e) => { if (!e.target.closest('button, .field')) box.skip() })
  edit?.addEventListener('click', () => {
    box.skip()
    file = 1 - file;
    [value.textContent, value.dataset.other] = [value.dataset.other, value.textContent]
    edit.textContent = file ? 'Put back' : label
    box.classList.toggle('stale', file !== played)
    box.classList.toggle('failed', fails && file === 1 && played === 1)
    if (!run && file) box.parentElement.classList.add('done') // nothing recorded to play
  })
  run?.addEventListener('click', async () => {
    box.skip()
    box.classList.remove('stale', 'failed')
    out.innerHTML = recorded[file]
    played = file
    await play(box)
    if (played === 1 && file === 1) { box.classList.toggle('failed', fails); box.parentElement.classList.add('done') }
  })
}

addEventListener('keydown', (e) => {
  if (e.altKey || e.ctrlKey || e.metaKey || e.shiftKey || e.target.closest('.field, input, textarea, button, summary, [tabindex]')) return
  const rel = { ArrowLeft: 'prev', ArrowRight: 'next' }[e.key]
  if (rel) document.querySelector(`.turn [rel=${rel}]`)?.click()
})
