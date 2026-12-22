import localFont from 'next/font/local';

/**
 * Шрифты лежат в репозитории (web/fonts), сборка не ходит в сеть.
 *
 * Раньше их скачивал next/font/google, и сборка срывалась: Google временами
 * отдаёт ссылки вида /l/font?kit=… без расширения файла, а загрузчик Next
 * берёт расширение из ссылки. Файлы — те же самые, что ставил он.
 *
 * Google делит шрифт на файлы по алфавитам. Здесь каждый файл — отдельный
 * вызов: unicode-range задаётся на вызов целиком. Общее имя font-family
 * склеивает их обратно в один шрифт, и браузер качает только нужные части.
 * Переменную и запасной шрифт с подогнанными метриками даёт файл latin;
 * preload включён у latin и cyrillic, остальное нужно лишь именам папок
 * на других языках.
 *
 * Порядок как у Google, latin последним: на общих символах (U+0304, U+0308)
 * побеждает файл, объявленный позже.
 *
 * Параметры должны быть литералами: их разбирает компилятор, а не JS.
 */

const manropeCyrillicExt = localFont({
  src: '../fonts/manrope-cyrillic-ext.woff2',
  weight: '400 800',
  style: 'normal',
  display: 'swap',
  adjustFontFallback: false,
  preload: false,
  declarations: [
    { prop: 'font-family', value: 'Manrope' },
    {
      prop: 'unicode-range',
      value:
        'U+0460-052F, U+1C80-1C8A, U+20B4, U+2DE0-2DFF, U+A640-A69F, U+FE2E-FE2F',
    },
  ],
});

const manropeCyrillic = localFont({
  src: '../fonts/manrope-cyrillic.woff2',
  weight: '400 800',
  style: 'normal',
  display: 'swap',
  adjustFontFallback: false,
  declarations: [
    { prop: 'font-family', value: 'Manrope' },
    {
      prop: 'unicode-range',
      value:
        'U+0301, U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116',
    },
  ],
});

const manropeGreek = localFont({
  src: '../fonts/manrope-greek.woff2',
  weight: '400 800',
  style: 'normal',
  display: 'swap',
  adjustFontFallback: false,
  preload: false,
  declarations: [
    { prop: 'font-family', value: 'Manrope' },
    {
      prop: 'unicode-range',
      value:
        'U+0370-0377, U+037A-037F, U+0384-038A, U+038C, U+038E-03A1, U+03A3-03FF',
    },
  ],
});

const manropeVietnamese = localFont({
  src: '../fonts/manrope-vietnamese.woff2',
  weight: '400 800',
  style: 'normal',
  display: 'swap',
  adjustFontFallback: false,
  preload: false,
  declarations: [
    { prop: 'font-family', value: 'Manrope' },
    {
      prop: 'unicode-range',
      value:
        'U+0102-0103, U+0110-0111, U+0128-0129, U+0168-0169, U+01A0-01A1, U+01AF-01B0, U+0300-0301, U+0303-0304, U+0308-0309, U+0323, U+0329, U+1EA0-1EF9, U+20AB',
    },
  ],
});

const manropeLatinExt = localFont({
  src: '../fonts/manrope-latin-ext.woff2',
  weight: '400 800',
  style: 'normal',
  display: 'swap',
  adjustFontFallback: false,
  preload: false,
  declarations: [
    { prop: 'font-family', value: 'Manrope' },
    {
      prop: 'unicode-range',
      value:
        'U+0100-02BA, U+02BD-02C5, U+02C7-02CC, U+02CE-02D7, U+02DD-02FF, U+0304, U+0308, U+0329, U+1D00-1DBF, U+1E00-1E9F, U+1EF2-1EFF, U+2020, U+20A0-20AB, U+20AD-20C4, U+2113, U+2C60-2C7F, U+A720-A7FF',
    },
  ],
});

export const manropeLatin = localFont({
  src: '../fonts/manrope-latin.woff2',
  weight: '400 800',
  style: 'normal',
  display: 'swap',
  variable: '--font-sans',
  declarations: [
    { prop: 'font-family', value: 'Manrope' },
    {
      prop: 'unicode-range',
      value:
        'U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+0304, U+0308, U+0329, U+2000-206F, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD',
    },
  ],
});

const jetbrainsMonoCyrillicExt = localFont({
  src: '../fonts/jetbrains-mono-cyrillic-ext.woff2',
  weight: '400 500',
  style: 'normal',
  display: 'swap',
  adjustFontFallback: false,
  preload: false,
  declarations: [
    { prop: 'font-family', value: 'JetBrains Mono' },
    {
      prop: 'unicode-range',
      value:
        'U+0460-052F, U+1C80-1C8A, U+20B4, U+2DE0-2DFF, U+A640-A69F, U+FE2E-FE2F',
    },
  ],
});

const jetbrainsMonoCyrillic = localFont({
  src: '../fonts/jetbrains-mono-cyrillic.woff2',
  weight: '400 500',
  style: 'normal',
  display: 'swap',
  adjustFontFallback: false,
  declarations: [
    { prop: 'font-family', value: 'JetBrains Mono' },
    {
      prop: 'unicode-range',
      value:
        'U+0301, U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116',
    },
  ],
});

const jetbrainsMonoGreek = localFont({
  src: '../fonts/jetbrains-mono-greek.woff2',
  weight: '400 500',
  style: 'normal',
  display: 'swap',
  adjustFontFallback: false,
  preload: false,
  declarations: [
    { prop: 'font-family', value: 'JetBrains Mono' },
    {
      prop: 'unicode-range',
      value:
        'U+0370-0377, U+037A-037F, U+0384-038A, U+038C, U+038E-03A1, U+03A3-03FF',
    },
  ],
});

const jetbrainsMonoVietnamese = localFont({
  src: '../fonts/jetbrains-mono-vietnamese.woff2',
  weight: '400 500',
  style: 'normal',
  display: 'swap',
  adjustFontFallback: false,
  preload: false,
  declarations: [
    { prop: 'font-family', value: 'JetBrains Mono' },
    {
      prop: 'unicode-range',
      value:
        'U+0102-0103, U+0110-0111, U+0128-0129, U+0168-0169, U+01A0-01A1, U+01AF-01B0, U+0300-0301, U+0303-0304, U+0308-0309, U+0323, U+0329, U+1EA0-1EF9, U+20AB',
    },
  ],
});

const jetbrainsMonoLatinExt = localFont({
  src: '../fonts/jetbrains-mono-latin-ext.woff2',
  weight: '400 500',
  style: 'normal',
  display: 'swap',
  adjustFontFallback: false,
  preload: false,
  declarations: [
    { prop: 'font-family', value: 'JetBrains Mono' },
    {
      prop: 'unicode-range',
      value:
        'U+0100-02BA, U+02BD-02C5, U+02C7-02CC, U+02CE-02D7, U+02DD-02FF, U+0304, U+0308, U+0329, U+1D00-1DBF, U+1E00-1E9F, U+1EF2-1EFF, U+2020, U+20A0-20AB, U+20AD-20C4, U+2113, U+2C60-2C7F, U+A720-A7FF',
    },
  ],
});

export const jetbrainsMonoLatin = localFont({
  src: '../fonts/jetbrains-mono-latin.woff2',
  weight: '400 500',
  style: 'normal',
  display: 'swap',
  variable: '--font-mono',
  declarations: [
    { prop: 'font-family', value: 'JetBrains Mono' },
    {
      prop: 'unicode-range',
      value:
        'U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+0304, U+0308, U+0329, U+2000-206F, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD',
    },
  ],
});

const instrumentSerifLatinExt = localFont({
  src: '../fonts/instrument-serif-italic-latin-ext.woff2',
  weight: '400',
  style: 'italic',
  display: 'swap',
  adjustFontFallback: false,
  preload: false,
  declarations: [
    { prop: 'font-family', value: 'Instrument Serif' },
    {
      prop: 'unicode-range',
      value:
        'U+0100-02BA, U+02BD-02C5, U+02C7-02CC, U+02CE-02D7, U+02DD-02FF, U+0304, U+0308, U+0329, U+1D00-1DBF, U+1E00-1E9F, U+1EF2-1EFF, U+2020, U+20A0-20AB, U+20AD-20C4, U+2113, U+2C60-2C7F, U+A720-A7FF',
    },
  ],
});

export const instrumentSerifLatin = localFont({
  src: '../fonts/instrument-serif-italic-latin.woff2',
  weight: '400',
  style: 'italic',
  display: 'swap',
  variable: '--font-serif',
  adjustFontFallback: 'Times New Roman',
  declarations: [
    { prop: 'font-family', value: 'Instrument Serif' },
    {
      prop: 'unicode-range',
      value:
        'U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+0304, U+0308, U+0329, U+2000-206F, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD',
    },
  ],
});
