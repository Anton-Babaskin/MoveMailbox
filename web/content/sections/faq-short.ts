/** Копия короткого FAQ на главной. Один файл на секцию — три языка рядом. */

export type FaqItem = {
  readonly q: string;
  readonly a: string;
};

export type FaqShortCopy = {
  readonly eyebrow: string;
  readonly h2: string;
  /** Две колонки по два вопроса: разметка требует именно такой формы. */
  readonly colA: readonly FaqItem[];
  readonly colB: readonly FaqItem[];
  readonly allLink: string;
};

export const faqShort = {
  ru: {
    eyebrow: 'FAQ',
    h2: 'Перед первым переносом',
    colA: [
      {
        q: 'Что происходит с моим паролем?',
        a: 'Остаётся на вашем компьютере, в памяти программы, пока идёт перенос. Он отправляется только вашим почтовым серверам и не записывается ни в историю, ни в журнал.',
      },
      {
        q: 'Удаляется ли старая почта?',
        a: 'Нет. Базовый сценарий — одностороннее копирование, источник не изменяется. Старый ящик стоит отключать только после сверки счётчиков папок.',
      },
    ],
    colB: [
      {
        q: 'Сколько это стоит?',
        a: 'Программа бесплатна, без лимита на объём и число писем. Регистрация не нужна.',
      },
      {
        q: 'Что делать, если перенос оборвался?',
        a: 'Запустить снова. imapsync сверяет, что уже лежит в назначении, и копирует только недостающее — повтор дешёвый и не создаёт дублей.',
      },
    ],
    allLink: 'Все вопросы и ответы',
  },
  en: {
    eyebrow: 'FAQ',
    h2: 'Before your first transfer',
    colA: [
      {
        q: 'What happens to my password?',
        a: 'It stays on your computer, in the program’s memory, while the transfer runs. It goes only to your mail servers and is not written to history or logs.',
      },
      {
        q: 'Does the old mail get deleted?',
        a: 'No. The default scenario is a one-way copy and the source is left untouched. Only switch the old mailbox off once you have compared the folder counts.',
      },
    ],
    colB: [
      {
        q: 'How much does it cost?',
        a: 'The program is free, with no cap on size or message count. No account is needed.',
      },
      {
        q: 'What if the transfer breaks off?',
        a: 'Start it again. imapsync checks what is already on the destination and copies only what is missing — a rerun is cheap and creates no duplicates.',
      },
    ],
    allLink: 'All questions and answers',
  },
  uk: {
    eyebrow: 'FAQ',
    h2: 'Перед першим перенесенням',
    colA: [
      {
        q: 'Що відбувається з моїм паролем?',
        a: 'Лишається на вашому комп’ютері, у пам’яті програми, доки триває перенесення. Він надсилається лише вашим поштовим серверам і не записується ні в історію, ні в журнал.',
      },
      {
        q: 'Чи видаляється стара пошта?',
        a: 'Ні. Базовий сценарій — одностороннє копіювання, джерело не змінюється. Стару скриньку варто вимикати лише після звіряння лічильників папок.',
      },
    ],
    colB: [
      {
        q: 'Скільки це коштує?',
        a: 'Програма безкоштовна, без ліміту на обсяг і кількість листів. Реєстрація не потрібна.',
      },
      {
        q: 'Що робити, якщо перенесення обірвалося?',
        a: 'Запустити знову. imapsync звіряє, що вже лежить у призначенні, і копіює лише те, чого бракує — повтор дешевий і не створює дублів.',
      },
    ],
    allLink: 'Усі запитання та відповіді',
  },
} as const satisfies Record<'ru' | 'en' | 'uk', FaqShortCopy>;
