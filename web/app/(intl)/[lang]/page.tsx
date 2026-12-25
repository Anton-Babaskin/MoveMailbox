import type { Metadata } from 'next';
import { PageSchema } from '@/components/page-schema';
import { Hero } from '@/components/sections/hero';
import { Workspace } from '@/components/sections/workspace';
import { TrustRow } from '@/components/sections/trust-row';
import { Security } from '@/components/sections/security';
import { Brief } from '@/components/sections/brief';
import { Quickstart } from '@/components/sections/quickstart';
import { PopularRoutes } from '@/components/sections/popular-routes';
import { Modes } from '@/components/sections/modes';
import { FaqShort } from '@/components/sections/faq-short';
import { Support } from '@/components/sections/support';
import { FinalCta } from '@/components/sections/final-cta';
import { pages } from '@/content/pages';
import { buildMetadata } from '@/lib/seo';
import { PREFIXED_LANGS, toLang } from '@/i18n/config';

export const dynamicParams = false;

export function generateStaticParams() {
  return PREFIXED_LANGS.map((lang) => ({ lang }));
}

export async function generateMetadata({
  params,
}: {
  params: Promise<{ lang: string }>;
}): Promise<Metadata> {
  const { lang } = await params;
  const l = toLang(lang);
  return buildMetadata({
    language: l,
    path: '',
    ...pages['/'][l],
  });
}

export default async function Page({
  params,
}: {
  params: Promise<{ lang: string }>;
}) {
  const { lang } = await params;
  const l = toLang(lang);
  return (
    <main>
      <PageSchema lang={l} path="" kind="home" />
      <Hero lang={l} />
      <Workspace lang={l} />
      <TrustRow lang={l} />
      {/* Плитки провайдеров сразу после формы: человек, который пришёл по
          запросу «перенести Gmail», получает свою страницу в один клик. */}
      <Quickstart lang={l} />
      {/* Готовые маршруты «из … в …» — прямые ссылки на страницы маршрутов.
          Без этого блока главная не вела ни на одну из них, и робот доходил
          до маршрутов только через каталог. */}
      <PopularRoutes lang={l} />
      <Security lang={l} />
      <Brief lang={l} />
      <Modes lang={l} />
      <FaqShort lang={l} />
      <Support lang={l} />
      <FinalCta lang={l} />
    </main>
  );
}
