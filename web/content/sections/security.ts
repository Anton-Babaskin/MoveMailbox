/** Копия секции «Безопасность». Один файл на секцию — три языка рядом. */
export const security = {
  ru: {
    eyebrow: 'Безопасность',
    h2a: 'Как мы защищаем ',
    h2b: 'ваши данные.',
    lede: 'Программе нужен доступ к обоим ящикам, иначе копировать письма нечем. Поэтому важно точно знать, куда попадают пароли и письма. Всё происходит на вашем компьютере.',
    go: 'Модель безопасности и сообщение об уязвимости',
    live: 'На вашем компьютере',
    items: [
      {
        title: 'Пароли не сохраняются',
        text: 'Пароль живёт в памяти, пока идёт перенос. Программе imapsync он передаётся через окружение, а не в аргументах команды. В истории и журналах его нет.',
      },
      {
        title: 'Соединение проверяется',
        text: 'Форма предлагает только SSL/TLS и STARTTLS. Сертификат почтового сервера проверяется всегда, отключить проверку нельзя.',
      },
      {
        title: 'Письма идут напрямую',
        text: 'Сообщения проходят через ваш компьютер со старого сервера на новый. На наши серверы они не попадают.',
      },
      {
        title: 'Что остаётся у вас',
        text: 'В истории хранятся адреса ящиков, счётчики и журнал переноса. Файл лежит в папке вашего пользователя, его можно удалить.',
      },
    ],
    footNote: 'Код на GitHub · ядро и клиенты на GitHub',
    footLink: 'Посмотреть код',
  },
  en: {
    eyebrow: 'Security',
    h2a: 'How we protect ',
    h2b: 'your data.',
    lede: 'The program needs access to both mailboxes, otherwise it has nothing to copy with. So it matters exactly where passwords and messages go. Everything happens on your own computer.',
    go: 'Security model and how to report a vulnerability',
    live: 'On your computer',
    items: [
      {
        title: 'Passwords are not saved',
        text: 'A password stays in memory while the transfer runs. It reaches the imapsync process through the environment, not through command arguments, and never appears in history or logs.',
      },
      {
        title: 'The connection is verified',
        text: 'The form offers SSL/TLS and STARTTLS only. The mail server certificate is always checked, and that check cannot be turned off.',
      },
      {
        title: 'Mail goes straight across',
        text: 'Messages pass through your computer from the old server to the new one. They never reach our servers.',
      },
      {
        title: 'What stays with you',
        text: 'History keeps mailbox addresses, counters and the transfer log. The file is in your own user folder and you can delete it.',
      },
    ],
    footNote: 'Code on GitHub · core and clients on GitHub',
    footLink: 'View the code',
  },
  uk: {
    eyebrow: 'Безпека',
    h2a: 'Як ми захищаємо ',
    h2b: 'ваші дані.',
    lede: 'Програмі потрібен доступ до обох скриньок, інакше копіювати листи нічим. Тому важливо точно знати, куди потрапляють паролі та листи. Усе відбувається на вашому комп’ютері.',
    go: 'Модель безпеки та повідомлення про вразливість',
    live: 'На вашому комп’ютері',
    items: [
      {
        title: 'Паролі не зберігаються',
        text: 'Пароль живе в пам’яті, доки триває перенесення. Програмі imapsync він передається через оточення, а не в аргументах команди. В історії та журналах його немає.',
      },
      {
        title: 'З’єднання перевіряється',
        text: 'Форма пропонує лише SSL/TLS і STARTTLS. Сертифікат поштового сервера перевіряється завжди, вимкнути перевірку не можна.',
      },
      {
        title: 'Листи йдуть напряму',
        text: 'Повідомлення проходять через ваш комп’ютер зі старого сервера на новий. На наші сервери вони не потрапляють.',
      },
      {
        title: 'Що лишається у вас',
        text: 'В історії зберігаються адреси скриньок, лічильники та журнал перенесення. Файл лежить у теці вашого користувача, його можна видалити.',
      },
    ],
    footNote: 'Код на GitHub · ядро та клієнти на GitHub',
    footLink: 'Переглянути код',
  },
} as const;
