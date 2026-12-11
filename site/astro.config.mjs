// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import { unified } from '@astrojs/markdown-remark';
import { remark_base_links } from './src/plugins/remark-base-links.mjs';

// The site is served from GitHub Pages at <owner>.github.io/<repo>/.
// If a custom domain is added later, set SITE to it and BASE to "/".
const site = process.env.SITE ?? 'https://dirtybirthdaycake.github.io';
const base = process.env.BASE ?? '/youre-missing-a-meeting';
const repo = 'https://github.com/dirtybirthdaycake/youre-missing-a-meeting';
const og_image = new URL(`${base.replace(/\/$/, '')}/og.png`, site).href;

export default defineConfig({
	site,
	base,
	trailingSlash: 'always',
	markdown: {
		processor: unified({ remarkPlugins: [[remark_base_links, { base }]] }),
	},
	integrations: [
		starlight({
			title: "You're Missing a Meeting",
			description:
				'A free, open-source tray app for Windows, macOS and Linux that reads your calendar feed and reminds you before every meeting, with a one-click Join button, webhooks and phone alerts.',
			logo: { src: './src/assets/icon.png', alt: '' },
			favicon: '/favicon.png',
			social: [{ icon: 'github', label: 'GitHub', href: repo }],
			editLink: { baseUrl: `${repo}/edit/main/site/` },
			lastUpdated: true,
			customCss: ['./src/styles/custom.css'],
			// The landing page's hero is our own; docs pages never set `hero`.
			components: {
				Hero: './src/components/LandingHero.astro',
				PageTitle: './src/components/PageTitle.astro',
				ThemeSelect: './src/components/ThemeToggle.astro',
			},
			head: [
				{ tag: 'meta', attrs: { property: 'og:image', content: og_image } },
				{ tag: 'meta', attrs: { property: 'og:image:width', content: '1200' } },
				{ tag: 'meta', attrs: { property: 'og:image:height', content: '630' } },
				{
					tag: 'meta',
					attrs: { property: 'og:image:alt', content: "You're Missing a Meeting: calendar reminders in your tray" },
				},
				{ tag: 'meta', attrs: { name: 'twitter:card', content: 'summary_large_image' } },
				{ tag: 'meta', attrs: { name: 'twitter:image', content: og_image } },
				{ tag: 'meta', attrs: { name: 'theme-color', content: '#4f46e5' } },
				{ tag: 'link', attrs: { rel: 'apple-touch-icon', href: `${base.replace(/\/$/, '')}/apple-touch-icon.png` } },
			],
			sidebar: [
				{
					label: 'Getting started',
					items: [
						'getting-started/install',
						'getting-started/first-run',
						'getting-started/calendar-link',
					],
				},
				{
					label: 'Guides',
					items: [
						'guides/tray-and-reminders',
						'guides/calendars',
						'guides/free-busy',
						'guides/change-alerts',
						'guides/webhooks',
						'guides/updates',
						'guides/headless',
						'guides/cloudflare-worker',
					],
				},
				{
					label: 'Reference',
					items: [
						'reference/configuration',
						'reference/files',
						'reference/command-line',
						'reference/webhook-payloads',
					],
				},
				{
					label: 'Help',
					items: ['troubleshooting', 'faq', 'security', 'build-from-source'],
				},
			],
		}),
	],
});
