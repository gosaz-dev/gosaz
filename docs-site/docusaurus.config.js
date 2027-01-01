// @ts-check
// Note: type annotations allow type checking and IDEs autocompletion

const fs = require('node:fs');
const path = require('node:path');
const lightCodeTheme = require('prism-react-renderer').themes.github;
const darkCodeTheme = require('prism-react-renderer').themes.nightOwl;

function readReleaseVersion() {
  const versionPath = path.resolve(__dirname, '..', 'cli', 'core', 'version.go');
  const raw = fs.readFileSync(versionPath, 'utf8');
  const match = raw.match(/const\s+fallbackVersion\s*=\s*"([^"]+)"/);
  return match ? match[1] : 'v0.7.0';
}

const releaseVersion = readReleaseVersion();
const siteUrl = 'https://gosaz-dev.github.io';
const baseUrl = '/gosaz/';
const canonicalSiteUrl = `${siteUrl}${baseUrl}`;

// Pages moved in the 2026-12 docs rewrite.
const DOC_REDIRECTS = [
  {from: '/docs/quickstart', to: '/docs/tutorial'},
  {from: ['/docs/features', '/docs/introduction'], to: '/docs/'},
  {from: ['/docs/compare', '/docs/compare/django', '/docs/compare/go-frameworks'], to: '/docs/'},
  {from: ['/docs/tutorial/models', '/docs/tutorial/api', '/docs/tutorial/admin'], to: '/docs/tutorial'},
  {from: ['/docs/community', '/docs/contributing/development', '/docs/contributing/extension-contracts'], to: '/docs/contributing'},
  {from: '/docs/contributing/versioning-and-support', to: '/docs/status'},
  {from: '/docs/orm', to: '/docs/querying'},
  {from: '/docs/filters', to: '/docs/filtering'},
  {from: '/docs/api-reference', to: '/docs/reference/fields'},
  {from: '/docs/api-reference/schema', to: '/docs/models'},
  {from: '/docs/api-reference/fields', to: '/docs/reference/fields'},
  {from: '/docs/api-reference/relations', to: '/docs/relations'},
  {from: '/docs/api-reference/queryset', to: '/docs/reference/queryset'},
  {from: '/docs/api-reference/manager', to: '/docs/reference/manager'},
  {from: '/docs/api-reference/hooks', to: '/docs/lifecycle'},
  {from: '/docs/api/data-access', to: '/docs/api/viewsets'},
  {from: '/docs/api/field-contract', to: '/docs/api/serializers'},
  {from: '/docs/validation-errors', to: '/docs/api/errors'},
  {from: '/docs/config/errors', to: '/docs/api/errors'},
  {from: '/docs/server/security', to: '/docs/security'},
  {from: '/docs/config/security', to: '/docs/security'},
  {from: '/docs/admin/config', to: '/docs/admin/models'},
  {from: '/docs/audit', to: '/docs/audit-log'},
  {from: '/docs/config/overview', to: '/docs/configuration'},
  {from: '/docs/config/app', to: '/docs/configuration'},
  {from: '/docs/config/database', to: '/docs/configuration'},
  {from: '/docs/config/logging', to: '/docs/configuration'},
  {from: '/docs/config/server', to: '/docs/configuration'},
];

const redirectUrls = new Set(
  DOC_REDIRECTS.flatMap((rule) => {
    const sources = Array.isArray(rule.from) ? rule.from : [rule.from];
    return sources.flatMap((src) => {
      const normalized = src.replace(/\/+$/, '');
      return [
        `${siteUrl}${baseUrl}${normalized.replace(/^\/+/, '')}`,
        `${siteUrl}${baseUrl}${normalized.replace(/^\/+/, '')}/`,
      ];
    });
  }),
);

const HIGH_PRIORITY_PATHS = new Set([
  `${canonicalSiteUrl}docs/`,
  `${canonicalSiteUrl}docs/installation/`,
  `${canonicalSiteUrl}docs/tutorial/`,
  `${canonicalSiteUrl}docs/models/`,
  `${canonicalSiteUrl}docs/querying/`,
  `${canonicalSiteUrl}docs/migrations/`,
  `${canonicalSiteUrl}docs/api/overview/`,
  `${canonicalSiteUrl}docs/admin/overview/`,
  `${canonicalSiteUrl}docs/identity/`,
  `${canonicalSiteUrl}docs/server/overview/`,
  `${canonicalSiteUrl}docs/cli/`,
  `${canonicalSiteUrl}docs/status/`,
]);

const LOW_PRIORITY_PATHS = new Set([
  `${canonicalSiteUrl}docs/changelog/`,
  `${canonicalSiteUrl}docs/contributing/`,
  `${canonicalSiteUrl}docs/roadmap/`,
  `${canonicalSiteUrl}docs/upgrading/`,
]);

// Set GOSAZ_GSC_VERIFICATION in GitHub Actions variables (or paste the token
// string here) to emit the Google Search Console ownership verification tag.
const gscVerificationToken = process.env.GOSAZ_GSC_VERIFICATION || '';

/** @type {import('@docusaurus/types').Config} */
const config = {
  title: 'Gosaz',
  tagline: 'Schema-first Go web framework for migrations, typed ORM queries, REST APIs and an embedded admin panel.',
  favicon: 'favicon.ico',

  url: siteUrl,
  baseUrl,

  organizationName: 'gosaz-dev',
  projectName: 'gosaz',

  customFields: {
    releaseVersion,
  },

  markdown: {
    hooks: {
      onBrokenMarkdownLinks: 'throw',
    },
  },
  onBrokenLinks: 'throw',

  trailingSlash: true,

  i18n: {
    defaultLocale: 'en',
    locales: ['en'],
  },

  stylesheets: [
    {
      href: 'https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&family=JetBrains+Mono:wght@400;500&display=swap',
      type: 'text/css',
    },
  ],

  headTags: [
    {
      tagName: 'link',
      attributes: {
        rel: 'preconnect',
        href: 'https://fonts.googleapis.com',
      },
    },
    {
      tagName: 'link',
      attributes: {
        rel: 'preconnect',
        href: 'https://fonts.gstatic.com',
        crossorigin: 'anonymous',
      },
    },
    {
      tagName: 'link',
      attributes: {
        rel: 'icon',
        type: 'image/png',
        sizes: '48x48',
        href: `${baseUrl}img/brand/gosaz-favicon-48.png`,
      },
    },
    {
      tagName: 'link',
      attributes: {
        rel: 'icon',
        type: 'image/png',
        sizes: '96x96',
        href: `${baseUrl}img/brand/gosaz-favicon-96.png`,
      },
    },
    {
      tagName: 'link',
      attributes: {
        rel: 'icon',
        type: 'image/png',
        sizes: '192x192',
        href: `${baseUrl}img/brand/gosaz-favicon-192.png`,
      },
    },
    {
      tagName: 'link',
      attributes: {
        rel: 'icon',
        type: 'image/svg+xml',
        href: `${baseUrl}img/brand/gosaz-icon-light.svg`,
      },
    },
    {
      tagName: 'link',
      attributes: {
        rel: 'apple-touch-icon',
        sizes: '180x180',
        href: `${baseUrl}img/brand/gosaz-apple-touch-icon.png`,
      },
    },
    {
      tagName: 'meta',
      attributes: {
        name: 'theme-color',
        media: '(prefers-color-scheme: light)',
        content: '#ffffff',
      },
    },
    {
      tagName: 'meta',
      attributes: {
        name: 'theme-color',
        media: '(prefers-color-scheme: dark)',
        content: '#0f1720',
      },
    },
    ...(gscVerificationToken
      ? [
          {
            tagName: 'meta',
            attributes: {
              name: 'google-site-verification',
              content: gscVerificationToken,
            },
          },
        ]
      : []),
    {
      tagName: 'script',
      attributes: {
        type: 'application/ld+json',
      },
      innerHTML: JSON.stringify({
        '@context': 'https://schema.org',
        '@graph': [
          {
            '@type': 'Organization',
            '@id': `${canonicalSiteUrl}#organization`,
            name: 'Gosaz',
            url: canonicalSiteUrl,
            logo: {
              '@type': 'ImageObject',
              url: `${canonicalSiteUrl}img/brand/gosaz-icon-light-512.png`,
              width: 512,
              height: 512,
            },
            sameAs: [
              'https://github.com/gosaz-dev/gosaz',
              'https://pkg.go.dev/github.com/gosaz-dev/gosaz',
              'https://github.com/gosaz-dev/ecommerce-example',
            ],
          },
          {
            '@type': 'WebSite',
            '@id': `${canonicalSiteUrl}#website`,
            name: 'Gosaz',
            alternateName: 'Gosaz Go Web Framework',
            url: canonicalSiteUrl,
            inLanguage: 'en',
            publisher: {
              '@id': `${canonicalSiteUrl}#organization`,
            },
          },
        ],
      }),
    },
  ],

  presets: [
    [
      'classic',
      /** @type {import('@docusaurus/preset-classic').Options} */
      ({
        docs: {
          sidebarPath: require.resolve('./sidebars.js'),
          editUrl: 'https://github.com/gosaz-dev/gosaz/tree/master/docs-site/',
          showLastUpdateAuthor: false,
          showLastUpdateTime: false,
        },
        blog: false,
        theme: {
          customCss: require.resolve('./src/css/custom.css'),
        },
        sitemap: {
          lastmod: 'date',
          changefreq: 'weekly',
          priority: 0.7,
          ignorePatterns: ['/gosaz/tags/**'],
          async createSitemapItems(params) {
            const {defaultCreateSitemapItems, ...rest} = params;
            const items = await defaultCreateSitemapItems(rest);
            return items
              .filter((item) => !redirectUrls.has(item.url))
              .map((item) => {
                if (item.url === canonicalSiteUrl) {
                  return {...item, priority: 1.0, changefreq: 'weekly'};
                }
                if (HIGH_PRIORITY_PATHS.has(item.url)) {
                  return {...item, priority: 0.9, changefreq: 'weekly'};
                }
                if (LOW_PRIORITY_PATHS.has(item.url)) {
                  return {...item, priority: 0.5, changefreq: 'monthly'};
                }
                if (item.url.includes('/docs/reference/')) {
                  return {...item, priority: 0.7, changefreq: 'monthly'};
                }
                return {...item, priority: 0.8, changefreq: 'weekly'};
              });
          },
        },
        gtag: undefined,
      }),
    ],
  ],

  themeConfig:
    /** @type {import('@docusaurus/preset-classic').ThemeConfig} */
    ({
      image: 'social-card.png',
      metadata: [
        {
          name: 'keywords',
          content:
            'gosaz, go web framework, golang web framework, django for go, go orm, golang orm, go migrations, go sql migrations, go admin panel, golang admin panel, go rest api framework, drf for go, go code generation, postgresql go, sqlite go',
        },
        {
          name: 'robots',
          content: 'index, follow, max-image-preview:large, max-snippet:-1, max-video-preview:-1',
        },
        {property: 'og:type', content: 'website'},
        {property: 'og:site_name', content: 'Gosaz'},
        {property: 'og:image:width', content: '1200'},
        {property: 'og:image:height', content: '630'},
        {
          property: 'og:image:alt',
          content: 'Gosaz Go web framework for migrations, typed ORM queries, REST APIs and an embedded admin panel',
        },
        {name: 'twitter:card', content: 'summary_large_image'},
        {
          name: 'twitter:image:alt',
          content: 'Gosaz Go web framework for migrations, typed ORM queries, REST APIs and an embedded admin panel',
        },
      ],
      navbar: {
        logo: {
          alt: 'Gosaz',
          src: 'img/brand/gosaz-horizontal-light.svg',
          srcDark: 'img/brand/gosaz-horizontal-dark.svg',
        },
        items: [
          {
            type: 'docSidebar',
            sidebarId: 'docs',
            position: 'left',
            label: 'Docs',
          },
          {
            to: '/docs/models',
            label: 'Models',
            position: 'left',
          },
          {
            to: '/docs/api/overview',
            label: 'REST API',
            position: 'left',
          },
          {
            to: '/docs/admin/overview',
            label: 'Admin',
            position: 'left',
          },
          {
            to: '/docs/cli',
            label: 'CLI',
            position: 'left',
          },
          {
            to: '/docs/status',
            label: 'Status',
            position: 'left',
          },
          {
            href: 'https://github.com/gosaz-dev/gosaz',
            label: 'GitHub',
            position: 'right',
          },
        ],
      },
      footer: {
        style: 'light',
        links: [
          {
            title: 'Start here',
            items: [
              {label: 'Introduction', to: '/docs/'},
              {label: 'Installation', to: '/docs/installation'},
              {label: 'Tutorial', to: '/docs/tutorial'},
              {label: 'Project status', to: '/docs/status'},
            ],
          },
          {
            title: 'Build',
            items: [
              {label: 'Models and schema', to: '/docs/models'},
              {label: 'Querying', to: '/docs/querying'},
              {label: 'Migrations', to: '/docs/migrations'},
              {label: 'REST API', to: '/docs/api/overview'},
              {label: 'Admin panel', to: '/docs/admin/overview'},
            ],
          },
          {
            title: 'Project',
            items: [
              {label: 'AI agent skills', to: '/docs/ai-skills'},
              {label: 'llms.txt', href: 'https://gosaz-dev.github.io/gosaz/llms.txt'},
              {label: 'Changelog', to: '/docs/changelog'},
              {label: 'Contributing', to: '/docs/contributing'},
              {label: 'Security', to: '/docs/security'},
              {label: 'GitHub repository', href: 'https://github.com/gosaz-dev/gosaz'},
              {label: 'Go package reference', href: 'https://pkg.go.dev/github.com/gosaz-dev/gosaz'},
            ],
          },
        ],
        copyright: `Copyright © ${new Date().getFullYear()} The Gosaz authors. MIT License.`,
      },
      prism: {
        theme: lightCodeTheme,
        darkTheme: darkCodeTheme,
        additionalLanguages: ['go', 'bash', 'yaml', 'sql', 'json', 'toml'],
      },
      colorMode: {
        defaultMode: 'light',
        disableSwitch: false,
        respectPrefersColorScheme: true,
      },
    }),

  plugins: [
    [
      '@docusaurus/plugin-client-redirects',
      {
        redirects: DOC_REDIRECTS,
      },
    ],
  ],

  staticDirectories: ['static'],
};

module.exports = config;
