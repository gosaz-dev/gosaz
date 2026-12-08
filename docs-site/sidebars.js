/**
 * Sidebar configuration for Gosaz documentation
 */

// @ts-check

/** @type {import('@docusaurus/plugin-content-docs').SidebarsConfig} */
const sidebars = {
  docs: [
    {
      type: 'category',
      label: 'Getting Started',
      items: ['index', 'introduction', 'tutorial/index', 'tutorial/models', 'tutorial/api', 'tutorial/admin', 'installation', 'project-layout', 'compare', 'status', 'upgrading'],
    },
    {
      type: 'category',
      label: 'Core Guides',
      items: ['models', 'relations', 'codegen', 'lifecycle', 'querying', 'transactions', 'migrations', 'filtering', 'testing'],
    },
    {
      type: 'category',
      label: 'Admin',
      items: ['admin/overview', 'admin/models', 'admin/actions', 'admin/filters', 'admin/ui', 'admin/extensions'],
    },
    {
      type: 'category',
      label: 'REST API',
      items: [
        'api/overview',
        'api/serializers',
        'api/viewsets',
        'api/authentication',
        'api/permissions',
        'api/throttling',
        'api/pagination',
        'api/versioning',
        'api/renderers-parsers',
        'api/errors',
        'api/openapi',
        'api/testing',
      ],
    },
    {
      type: 'category',
      label: 'Server, Identity & Ops',
      items: ['identity', 'server/overview', 'server/middleware', 'server/health', 'configuration', 'logging', 'operations', 'audit-log', 'deployment'],
    },
    {
      type: 'category',
      label: 'Reference',
      items: [
        'cli',
        'reference/cli',
        'reference/fields',
        'reference/queryset',
        'reference/manager',
      ],
    },
    {
      type: 'category',
      label: 'AI & Project',
      items: [
        'ai-skills',
        'changelog',
        'roadmap',
        'contributing',
        'security',
      ],
    },
  ],
};

module.exports = sidebars;
