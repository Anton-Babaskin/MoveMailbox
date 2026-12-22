import { IconSprite } from '@/components/icon-sprite';
import { PageEffects } from '@/components/page-effects';
import { SiteHeader } from '@/components/site-header';
import { SiteFooter } from '@/components/site-footer';
import { LangSuggest } from '@/components/lang-suggest';
import { bootScript } from '@/lib/boot-script';
import { instrumentSerifLatin, jetbrainsMonoLatin, manropeLatin } from '@/lib/fonts';
import { HTML_LANG, type Lang } from '@/i18n/config';
import '@/app/globals.css';

/**
 * Общий каркас страницы. Вызывается из двух корневых layout — русского
 * и языкового: атрибут lang у <html> должен быть настоящим, а не
 * выставляться скриптом, иначе краулер видит на всех страницах русский.
 */
export function SiteShell({
  lang,
  children,
  notFound = false,
}: {
  lang: Lang;
  children: React.ReactNode;
  /** Прокидывается в шапку: см. SiteHeader. */
  notFound?: boolean;
}) {
  return (
    <html lang={HTML_LANG[lang]} suppressHydrationWarning>
      <head>
        {/* Заголовками это не поставить: на GitHub Pages раздаётся голая
            статика. Современные браузеры и так берут этот режим по умолчанию,
            но полагаться на умолчание браузера в правиле, которое решает,
            уйдёт ли полный адрес страницы на чужой домен, не стоит. */}
        <meta name="referrer" content="strict-origin-when-cross-origin" />
        <script dangerouslySetInnerHTML={{ __html: bootScript }} />
      </head>
      <body className={`${manropeLatin.variable} ${jetbrainsMonoLatin.variable} ${instrumentSerifLatin.variable}`}>
        <IconSprite />
        <div className="aura" aria-hidden="true" />
        <PageEffects />
        <SiteHeader lang={lang} notFound={notFound} />
        {/* Предложение языка — полосой в потоке под шапкой, а не карточкой в
            углу: в углу оно перекрывало поля формы переноса. */}
        <LangSuggest lang={lang} />
        {children}
        <SiteFooter lang={lang} />
      </body>
    </html>
  );
}
