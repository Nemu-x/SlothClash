(function (data) {
  document.documentElement.classList.add('js')

  // The big button follows the visitor's system.
  const ua = navigator.userAgent
  const phone = /Android|iPhone|iPad|Mobile/.test(ua) || (/Mac/.test(ua) && navigator.maxTouchPoints > 1)
  const system = phone ? 'any' : /Mac/.test(ua) ? 'mac' : /Linux|X11/.test(ua) ? 'linux' : 'windows'
  const get = document.getElementById('get')
  ;[get.textContent, get.href] = data.downloads[system] || data.downloads.any

  // The awake sloth looks at the pointer.
  const eyes = document.querySelector('.eyes')
  const pupils = document.querySelectorAll('.pupil')
  addEventListener('pointermove', (event) => {
    const box = eyes.getBoundingClientRect()
    const x = event.clientX - (box.left + box.width / 2)
    const y = event.clientY - (box.top + box.height * 0.46)
    const distance = Math.hypot(x, y) || 1
    const reach = Math.min(distance / 12, 12)
    for (const pupil of pupils) pupil.style.transform = `translate(${(x / distance) * reach}px, ${(y / distance) * reach}px)`
  }, { passive: true })

  for (const button of document.querySelectorAll('.cmd button')) {
    const label = button.textContent
    button.addEventListener('click', async () => {
      await navigator.clipboard.writeText(button.previousElementSibling.textContent.trim())
      button.textContent = button.dataset.done
      setTimeout(() => { button.textContent = label }, 1800)
    })
  }
})(DATA)
