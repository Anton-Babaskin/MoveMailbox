import { downloads } from '@/content/sections/downloads';
import { getRelease } from '@/data/downloads';
import { archiveName, downloadUrl, platforms } from '@/data/platforms.mjs';
import { href, type Lang } from '@/i18n/config';
import { SITE } from '@/lib/seo';

/**
 * Прямые ссылки на файлы для каждой системы.
 *
 * Систему выбирает человек: по браузеру нельзя надёжно отличить Mac с Intel от
 * Apple Silicon, а качают часто для другого компьютера. Обычные ссылки работают
 * и без JavaScript.
 */
export function Downloads({ lang, pageTitle = false }: { lang: Lang; pageTitle?: boolean }) {
  const t = downloads[lang];
  const Heading = pageTitle ? 'h1' : 'h2';
  const release = getRelease();
  if (!release) {
    return (
      <section className="shell dl" id="workspace">
        <Heading>{t.eyebrow}</Heading>
        <a className="btn btn-p" href={SITE + href(lang, '/download')} target="_blank" rel="noreferrer">{t.onSite}</a>
      </section>
    );
  }
  const { tag, files } = release;
  return (
    // Якорь workspace сохранён: на него ведут страницы маршрутов, гайдов и блога.
    <section className="shell dl" id="workspace">
      <div className="head-wide">
        <p className="eyebrow">{t.eyebrow}</p>
        <Heading>{t.h2a}<span className="ital">{t.h2b}</span></Heading>
        <p className="lede" style={{ marginTop: '16px' }}>{t.lede}</p>
      </div>
      <ul className="dl-list">
        {platforms.map((p) => (
          <li key={p.key}>
            <a className="dl-item" href={downloadUrl(tag, archiveName(tag, p))}>
              <svg aria-hidden="true"><use href={`#${p.icon}`} /></svg>
              <span className="dl-name"><b>{t.names[p.key]}</b><small>{t.hints[p.key]}</small></span>
              <span className="dl-act"><svg aria-hidden="true"><use href="#dl" /></svg>{t.action}
                <small>.{p.ext} · {t.size.replace('{n}', String(Math.max(1, Math.round(files[p.key].bytes / 1e6))))}</small></span>
            </a>
          </li>
        ))}
      </ul>
      <p className="note">{t.macHelp}</p>
      <div className="dl-first">
        <h3>{t.firstTitle}</h3>
        <p>{t.firstText}</p>
        <dl>
          {t.first.map(([system, steps]) => (<div key={system}><dt>{system}</dt><dd>{steps}</dd></div>))}
        </dl>
      </div>
      <details className="dl-sums">
        <summary>{t.version.replace('{v}', tag.replace(/^v/, ''))} · {t.checksum}</summary>
        <dl>
          {platforms.map((p) => (
            <div key={p.key}><dt>{t.names[p.key]}</dt><dd><code>{files[p.key].sha256}</code></dd></div>
          ))}
        </dl>
      </details>
      <p className="note"><a href="https://github.com/Anton-Babaskin/MoveMailbox#readme" target="_blank" rel="noreferrer">{t.docker}</a></p>
    </section>
  );
}
