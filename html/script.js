// Переводы
const translations = {
  ru: {
    title: 'ASCII Art Generator ✨',
    subtitle: 'Преобразуйте текст в стильный ASCII-арт',
    resultTitle: 'Результат 🎯',
    resultSubtitle: 'ASCII Artwork',
    inputLabel: 'Введите текст:',
    formatLabel: 'Выберите формат:',
    placeholder: 'Напишите что-нибудь крутое... 😎',
    submitBtn: '🚀 Создать',
    outputPlaceholder: 'Ваш ASCII-арт появится здесь... ✨',
    errorMessage: 'Ошибка при отправке запроса 😕',
    themeLight: '☀️ Светлая',
    themeDark: '🌙 Тёмная'
  },
  en: {
    title: 'ASCII Art Generator ✨',
    subtitle: 'Transform text into stylish ASCII art',
    resultTitle: 'Result 🎯',
    resultSubtitle: 'ASCII Artwork',
    inputLabel: 'Enter text:',
    formatLabel: 'Choose format:',
    placeholder: 'Write something cool... 😎',
    submitBtn: '🚀 Generate',
    outputPlaceholder: 'Your ASCII art will appear here... ✨',
    errorMessage: 'Error sending request 😕',
    themeLight: '☀️ Light',
    themeDark: '🌙 Dark'
  }
};

let currentLang = 'ru';
let currentTheme = 'dark';

// Функция смены языка
function changeLanguage(lang) {
  currentLang = lang;
  const t = translations[lang];
  
  document.querySelector('h1').textContent = t.title;
  document.querySelector('.subtitle').textContent = t.subtitle;
  document.querySelector('.output-title').textContent = t.resultTitle;
  document.querySelector('.output-subtitle').textContent = t.resultSubtitle;
  document.querySelector('label[for="text"]').textContent = t.inputLabel;
  document.querySelector('label[for="format"]').textContent = t.formatLabel;
  document.querySelector('#text').placeholder = t.placeholder;
  document.querySelector('button[type="submit"]').textContent = t.submitBtn;
  
  // Обновляем placeholder в CSS
  const style = document.createElement('style');
  style.textContent = `pre#ascii-output:empty::before { content: '${t.outputPlaceholder}'; }`;
  document.head.appendChild(style);

  // Обновляем активные кнопки языка
  document.querySelectorAll('[id^="lang-"]').forEach(btn => btn.classList.remove('active'));
  document.getElementById(`lang-${lang}`).classList.add('active');
  
  // Обновляем текст кнопки темы
  updateThemeButtonText();
}

// Функция смены темы
function toggleTheme() {
  currentTheme = currentTheme === 'dark' ? 'light' : 'dark';
  document.documentElement.setAttribute('data-theme', currentTheme);
  updateThemeButtonText();
}

function updateThemeButtonText() {
  const themeBtn = document.getElementById('theme-toggle');
  const t = translations[currentLang];
  themeBtn.textContent = currentTheme === 'dark' ? t.themeLight : t.themeDark;
}

// Мемные звуковые эффекты (используем Web Audio API)
function playMemeSound(frequency = 440, duration = 200) {
  try {
    const audioContext = new (window.AudioContext || window.webkitAudioContext)();
    const oscillator = audioContext.createOscillator();
    const gainNode = audioContext.createGain();
    
    oscillator.connect(gainNode);
    gainNode.connect(audioContext.destination);
    
    oscillator.frequency.setValueAtTime(frequency, audioContext.currentTime);
    gainNode.gain.setValueAtTime(0.1, audioContext.currentTime);
    gainNode.gain.exponentialRampToValueAtTime(0.01, audioContext.currentTime + duration / 1000);
    
    oscillator.start(audioContext.currentTime);
    oscillator.stop(audioContext.currentTime + duration / 1000);
  } catch (e) {
    // Игнорируем ошибки звука
  }
}

// ЭПИЧНЫЙ конфетти эффект при успешном создании ASCII
function createConfetti() {
  for (let i = 0; i < 50; i++) {
    const confetti = document.createElement('div');
    confetti.style.cssText = `
      position: fixed;
      width: 10px;
      height: 10px;
      background: ${['#ff0000', '#00ff00', '#0000ff', '#ffff00', '#ff00ff', '#00ffff', '#ff6b00', '#ff1493'][Math.floor(Math.random() * 8)]};
      top: -10px;
      left: ${Math.random() * 100}vw;
      z-index: 1000;
      pointer-events: none;
      animation: confetti-fall ${2 + Math.random() * 3}s linear forwards;
      transform: rotate(${Math.random() * 360}deg);
    `;
    document.body.appendChild(confetti);
    
    setTimeout(() => confetti.remove(), 5000);
  }
}

// Функция автоматической адаптации размера ASCII-арта
function adjustAsciiSize() {
  const output = document.getElementById('ascii-output');
  const text = output.textContent;
  
  if (!text || text.trim() === '') return;
  
  const container = output;
  const containerWidth = container.clientWidth;
  const lines = text.split('\n');
  const maxLineLength = Math.max(...lines.map(line => line.length));
  
  // Вычисляем оптимальный размер шрифта
  const baseFontSize = Math.min(
    Math.floor(containerWidth / maxLineLength * 0.6),
    14
  );
  
  const fontSize = Math.max(baseFontSize, 6); // Минимум 6px
  output.style.fontSize = fontSize + 'px';
  
  // Корректируем межстрочный интервал
  if (fontSize <= 8) {
    output.style.lineHeight = '0.9';
  } else if (fontSize <= 10) {
    output.style.lineHeight = '1.0';
  } else {
    output.style.lineHeight = '1.1';
  }
}

// Обработчик формы ASCII
document.getElementById('ascii-form').addEventListener('submit', async function (e) {
  e.preventDefault();

  const text = document.getElementById('text').value;
  const format = document.getElementById('format').value;

  const formData = new URLSearchParams();
  formData.append('text', text);
  formData.append('format', format);

  try {
    const response = await fetch('/ascii-art', {
      method: 'POST',
      headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
      body: formData.toString()
    });

    const result = await response.text();
    const output = document.getElementById('ascii-output');
    output.textContent = result;
    
    // МЕМНЫЙ ЭФФЕКТ! 🎉
    createConfetti();
    
    // Автоматически подстраиваем размер
    setTimeout(adjustAsciiSize, 100);
  } catch (err) {
    const t = translations[currentLang];
    document.getElementById('ascii-output').textContent = t.errorMessage;
  }
});

// Добавляем тонкие звуковые эффекты
document.addEventListener('DOMContentLoaded', () => {
  // Звук только при клике на основную кнопку
  const submitBtn = document.querySelector('button[type="submit"]');
  if (submitBtn) {
    submitBtn.addEventListener('click', () => playMemeSound(1000, 200));
  }
});

// Обработчики событий
document.getElementById('lang-ru').addEventListener('click', () => changeLanguage('ru'));
document.getElementById('lang-en').addEventListener('click', () => changeLanguage('en'));
document.getElementById('theme-toggle').addEventListener('click', toggleTheme);

// Адаптация при изменении размера окна
window.addEventListener('resize', () => {
  setTimeout(adjustAsciiSize, 100);
});

// Инициализация
updateThemeButtonText(); 