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

export const metadata: Metadata = buildMetadata({
  language: 'ru',
  path: '',
  ...pages['/'].ru,
});

export default function Page() {
  return (
    <main>
      <PageSchema lang={"ru"} path={""} kind="home" />
      <Hero lang={'ru'} />
      <Workspace lang={'ru'} />
      <TrustRow lang={'ru'} />
      {/* Плитки провайдеров сразу после формы: человек, который пришёл по
          запросу «перенести Gmail», получает свою страницу в один клик. */}
      <Quickstart lang={'ru'} />
      {/* Готовые маршруты «из … в …» — прямые ссылки на страницы маршрутов.
          Без этого блока главная не вела ни на одну из них, и робот доходил
          до маршрутов только через каталог. */}
      <PopularRoutes lang={'ru'} />
      <Security lang={'ru'} />
      <Brief lang={'ru'} />
      <Modes lang={'ru'} />
      <FaqShort lang={'ru'} />
      <Support lang={'ru'} />
      <FinalCta lang={'ru'} />
    </main>
  );
}
