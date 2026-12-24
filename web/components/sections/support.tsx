import { support } from '@/content/sections/support';
import { contactEmail, donateUrl } from '@/data/support';
import type { Lang } from '@/i18n/config';

export function Support({ lang }: { lang: Lang }) {
  const t = support[lang];
  return (
    <section className="shell support" id="support">
      {donateUrl && (
        <div className="support-card">
          <h2>{t.donateTitle}</h2>
          <p>{t.donateText}</p>
          <a className="btn btn-p" href={donateUrl} target="_blank" rel="noreferrer">{t.donateAction}</a>
          <small>{t.donateNote}</small>
        </div>
      )}
      <div className="support-card">
        <h2>{t.customTitle}</h2>
        <p>{t.customText}</p>
        <a className="btn btn-g" href={`mailto:${contactEmail}?subject=${encodeURIComponent(t.subject)}`}>{t.customAction}</a>
        <small>{contactEmail}</small>
      </div>
    </section>
  );
}
