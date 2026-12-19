const $ = id => document.getElementById(id)
const form = $('editor')
const drop = $('drop')
const save = form.querySelector('button')
let contacts = []
let busy = false

function message(text, error = false) {
  $('notice').textContent = text
  $('notice').classList.toggle('error', error)
}

function element(tag, text, style = '') {
  const node = document.createElement(tag)
  node.className = style
  node.textContent = text
  return node
}

function render() {
  const list = $('list')
  const query = $('search').value.toLowerCase().trim()
  const matches = contacts.filter(c =>
    [c.name, c.company, c.phone, c.email, c.position].join(' ').toLowerCase().includes(query)
    || (/^[+0-9 ()-]+$/.test(query) && c.phone.replace(/\D/g,'').includes(query.replace(/\D/g,''))))
  $('count').textContent = matches.length
  list.replaceChildren()
  if (!matches.length) {
    list.innerHTML = '<div class="empty"><svg width="64" height="64" viewBox="0 0 32 32" stroke="currentColor" stroke-width="1.8" fill="none"><rect x="5" y="3" width="23" height="26" rx="4"/><circle cx="17" cy="13" r="4"/><path d="M10 24a7 6 0 0 1 14 0M2 10h6M2 16h6M2 22h6"/></svg></div>'
    list.firstChild.append(element('strong', query ? 'Ничего не найдено' : 'Пока нет контактов'),
      element('small', query ? 'Измените запрос' : 'Загрузите визитку, чтобы добавить первый контакт'))
  }
  for (const c of matches) {
    const row = document.createElement('article')
    const initials = c.name.trim().split(/\s+/).slice(0,2).map(s => s[0]).join('')
    const info = document.createElement('div')
    info.append(element('b', c.name), element('small', [c.position,c.company].filter(Boolean).join(' · ')))
    const links = element('div', '', 'links')
    const phone = element('a', c.phone)
    phone.href = 'tel:' + c.phone.replace(/[^+0-9]/g, '')
    links.append(phone)
    if (c.email) {
      const email = element('a', c.email)
      email.href = 'mailto:' + encodeURIComponent(c.email)
      links.append(email)
    }
    row.append(element('span', initials.toUpperCase(), 'avatar'), info, links)
    list.append(row)
  }
}

async function refresh() {
  try {
    const response = await fetch('/contacts')
    if (!response.ok) throw Error()
    contacts = ((await response.json()).contacts || []).reverse()
    render()
  } catch {
    $('list').textContent = 'Не удалось загрузить контакты. Обновите страницу.'
  }
}

async function scan(file) {
  if (!file || busy) return
  if (!['image/jpeg','image/png'].includes(file.type) || file.size > 10485760)
    return message('Выберите JPG или PNG размером до 10 МБ.', true)
  busy = true
  form.hidden = true
  form.reset()
  $('intro').hidden = true
  const preview = $('preview')
  URL.revokeObjectURL(preview.src)
  preview.src = URL.createObjectURL(file)
  preview.hidden = false
  $('choose').textContent = 'Заменить фото'
  message('Распознаём визитку…')
  try {
    const response = await fetch('/recognize', {method:'POST', body:file})
    if (!response.ok) throw Error(await response.text())
    const data = await response.json()
    for (const field of form.querySelectorAll('input')) field.value = data[field.name] || ''
    message(data.name && data.phone ? 'Проверьте данные перед сохранением.' : 'Заполните недостающие поля. Имя и телефон обязательны.')
  } catch (error) {
    message(error.message + ' Можно заполнить поля вручную.', true)
  } finally {
    form.hidden = false
    busy = false
  }
}

async function post(path, body) {
  const response = await fetch(path, {method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)})
  if (!response.ok) throw Error('Ошибка сохранения. Проверьте поля и номер телефона.')
  return response.json()
}

form.onsubmit = async event => {
  event.preventDefault()
  if (busy) return
  const data = Object.fromEntries(new FormData(form))
  for (const key in data) data[key] = data[key].trim()
  if (!data.name || !/\d/.test(data.phone)) return message('Введите имя и номер телефона.', true)
  busy = save.disabled = true
  try {
    const duplicate = await post('/contacts/check-duplicate', {phone:data.phone})
    if (duplicate.exists) return message('Этот телефон уже есть в книге.', true)
    await post('/contacts', data)
    form.hidden = true
    form.reset()
    URL.revokeObjectURL($('preview').src)
    $('preview').hidden = true
    $('intro').hidden = false
    $('choose').textContent = 'Выбрать фото'
    $('search').value = ''
    message('Контакт сохранён')
    await refresh()
  } catch (error) {
    message(error.message, true)
  } finally {
    busy = save.disabled = false
  }
}

$('search').oninput = render
$('photo').onchange = e => { scan(e.target.files[0]); e.target.value = '' }
drop.onkeydown = e => {
  if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); $('photo').click() }
}
drop.ondragover = e => { e.preventDefault(); drop.classList.add('active') }
drop.ondragleave = () => drop.classList.remove('active')
drop.ondrop = e => {
  e.preventDefault()
  drop.classList.remove('active')
  scan(e.dataTransfer.files[0])
}
refresh()

