/** Копия секции «Режимы». Один файл на секцию — три языка рядом. */
export const modes = {
  ru: {
    eyebrow: 'Два способа запуска',
    h2a: 'На своём компьютере ',
    h2b: 'или на своём сервере.',
    lede: 'Программа для компьютера подходит для разового переноса. Docker удобен, если ящиков много или перенос должен идти на сервере.',
    desktop: {
      h3: 'Программа для компьютера',
      t: 'Скачайте, распакуйте и запустите: форма откроется в браузере. Письма идут напрямую между вашими серверами.',
      go: 'Скачать программу',
      ticks: [
        'Без лимита на объём',
        'Локальная история и технический журнал',
        'imapsync уже внутри, ставить его не нужно',
      ],
    },
    selfHosted: {
      h3: 'Свой сервер',
      t1: 'Один ',
      t2: ' — и веб-интерфейс поднимается у вас. Почта проходит через ваш сервер, без инфраструктуры MoveMailbox.',
      ticks: [
        'Никаких лимитов по объёму и числу ящиков',
        'SQLite-история без открытых паролей',
        'Пароли уходят в процесс imapsync и не сохраняются',
      ],
      go: 'Docker и systemd',
    },
  },
  en: {
    eyebrow: 'Two ways to run it',
    h2a: 'On your computer ',
    h2b: 'or on your server.',
    lede: 'The desktop program suits a one-off transfer. Docker is handy when there are many mailboxes or the transfer should run on a server.',
    desktop: {
      h3: 'Desktop program',
      t: 'Download, unpack and start it: the form opens in your browser. Mail goes straight between your servers.',
      go: 'Download the program',
      ticks: [
        'No limit on size',
        'Local history and a technical log',
        'imapsync is included, nothing to install',
      ],
    },
    selfHosted: {
      h3: 'Your own server',
      t1: 'A single ',
      t2: ' and the web interface comes up on your side. Mail goes through your own server, with no MoveMailbox infrastructure involved.',
      ticks: [
        'No limits on size or number of mailboxes',
        'SQLite history with no plaintext passwords',
        'Passwords go to the imapsync process and are not stored',
      ],
      go: 'Docker and systemd',
    },
  },
  uk: {
    eyebrow: 'Два способи запуску',
    h2a: 'На своєму комп’ютері ',
    h2b: 'або на своєму сервері.',
    lede: 'Програма для комп’ютера підходить для разового перенесення. Docker зручний, якщо скриньок багато або перенесення має йти на сервері.',
    desktop: {
      h3: 'Програма для комп’ютера',
      t: 'Завантажте, розпакуйте й запустіть: форма відкриється в браузері. Листи йдуть напряму між вашими серверами.',
      go: 'Завантажити програму',
      ticks: [
        'Без ліміту на обсяг',
        'Локальна історія та технічний журнал',
        'imapsync уже всередині, встановлювати його не треба',
      ],
    },
    selfHosted: {
      h3: 'Власний сервер',
      t1: 'Один ',
      t2: ' — і вебінтерфейс піднімається у вас. Пошта проходить через ваш сервер, без інфраструктури MoveMailbox.',
      ticks: [
        'Жодних лімітів за обсягом і кількістю скриньок',
        'SQLite-історія без відкритих паролів',
        'Паролі йдуть у процес imapsync і не зберігаються',
      ],
      go: 'Docker і systemd',
    },
  },
} as const;
