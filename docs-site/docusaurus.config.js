// @ts-check
// Note: type annotations allow type checking and IDEs autocompletion

const lightCodeTheme = require('prism-react-renderer').themes.github;
const darkCodeTheme = require('prism-react-renderer').themes.nightOwl;

/** @type {import('@docusaurus/types').Config} */
const config = {
  title: 'Gosaz',
  tagline: 'Define a model once. Get migrations, a REST API and an admin panel.',
  favicon: 'img/brand/gosaz-icon-light.svg',

  url: 'https://gosaz-dev.github.io',
  baseUrl: '/gosaz/',

  organizationName: 'gosaz-dev',
  projectName: 'gosaz',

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
        gtag: undefined,
      }),
    ],
  ],

  themeConfig:
    /** @type {import('@docusaurus/preset-classic').ThemeConfig} */
    ({
      image: 'social-card.png',
      metadata: [
        {name: 'keywords', content: 'go, golang, web framework, orm, migrations, admin panel, rest api, code generation, postgresql, sqlite'},
        {property: 'og:type', content: 'website'},
        {property: 'og:site_name', content: 'Gosaz'},
        {name: 'twitter:card', content: 'summary_large_image'},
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
        // Pages moved in the 2026-12 docs rewrite.
        redirects: [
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
        ],
      },
    ],
  ],

  staticDirectories: ['static'],
};

module.exports = config;
