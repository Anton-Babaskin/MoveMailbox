import type { Metadata } from 'next';
import { PageSchema } from '@/components/page-schema';
import { Modes } from '@/components/sections/modes';
import { DesktopApp } from '@/components/sections/desktop-app';
import { Downloads } from '@/components/sections/downloads';
import { Support } from '@/components/sections/support';
import { FinalCta } from '@/components/sections/final-cta';
import { pages } from '@/content/pages';
import { buildMetadata } from '@/lib/seo';

export const metadata: Metadata = buildMetadata({
  language: 'ru',
  path: '/download',
  ...pages['/download'].ru,
});

export default function Page() {
  return (
    <main>
      <PageSchema lang={"ru"} path={"/download"} kind="app" />
      <Downloads lang={'ru'} pageTitle />
      <DesktopApp lang={'ru'} />
      <Modes lang={'ru'} />
      <Support lang={'ru'} />
      <FinalCta lang={'ru'} />
    </main>
  );
}
