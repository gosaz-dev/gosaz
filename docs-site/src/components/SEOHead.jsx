import React from 'react';
import Head from '@docusaurus/Head';
import useDocusaurusContext from '@docusaurus/useDocusaurusContext';

/**
 * Adds page-level structured data (JSON-LD) and social metadata that Docusaurus
 * <Layout> does not emit by default, without duplicating canonical/description tags.
 */
export default function SEOHead({
  title,
  description,
  keywords = [],
  image = '/social-card.png',
  url = '/',
}) {
  const {siteConfig} = useDocusaurusContext();
  const releaseVersion = siteConfig.customFields?.releaseVersion || 'v0.7.0';
  const siteBaseUrl = `${siteConfig.url}${siteConfig.baseUrl}`;
  const normalizedBaseUrl = siteBaseUrl.endsWith('/')
    ? siteBaseUrl.slice(0, -1)
    : siteBaseUrl;
  const fullUrl = url === '/'
    ? `${normalizedBaseUrl}/`
    : `${normalizedBaseUrl}${url}`;
  const imageUrl = image.startsWith('http')
    ? image
    : `${normalizedBaseUrl}${image}`;
  const keywordsString = Array.isArray(keywords) ? keywords.join(', ') : keywords;
  const metaDescription = description || siteConfig.tagline;

  const structuredData = {
    '@context': 'https://schema.org',
    '@graph': [
      {
        '@type': 'SoftwareApplication',
        '@id': `${normalizedBaseUrl}/#software`,
        name: 'Gosaz',
        alternateName: 'Gosaz Go Web Framework',
        applicationCategory: 'DeveloperApplication',
        applicationSubCategory: 'Web Framework',
        operatingSystem: 'Linux, macOS, Windows',
        softwareVersion: releaseVersion,
        description: metaDescription,
        url: fullUrl,
        image: imageUrl,
        downloadUrl: 'https://github.com/gosaz-dev/gosaz/releases',
        installUrl: `${normalizedBaseUrl}/docs/installation/`,
        releaseNotes: `${normalizedBaseUrl}/docs/changelog/`,
        license: 'https://opensource.org/licenses/MIT',
        programmingLanguage: 'Go',
        featureList: [
          'Schema-first Go models with AST code generation',
          'Compile-time typed ORM managers and immutable querysets',
          'Single-file SQL and Go database migrations for PostgreSQL and SQLite',
          'DRF-style REST API ViewSets, serializers, filtering, throttling and OpenAPI 3.0',
          'Embedded React 19 admin panel with list filters, bulk actions, audit history and UI extensions',
          'Built-in identity, sessions, JWT and token authentication, CSRF and production security checks',
        ],
        author: {
          '@id': `${normalizedBaseUrl}/#organization`,
        },
        offers: {
          '@type': 'Offer',
          price: '0',
          priceCurrency: 'USD',
        },
      },
      {
        '@type': 'SoftwareSourceCode',
        '@id': `${normalizedBaseUrl}/#source`,
        name: 'Gosaz',
        codeRepository: 'https://github.com/gosaz-dev/gosaz',
        programmingLanguage: {
          '@type': 'ComputerLanguage',
          name: 'Go',
        },
        runtimePlatform: 'Go 1.26.11+',
        license: 'https://opensource.org/licenses/MIT',
        version: releaseVersion,
        targetProduct: {
          '@id': `${normalizedBaseUrl}/#software`,
        },
      },
    ],
  };

  return (
    <Head>
      {title && <title>{title}</title>}
      {title && <meta property="og:title" content={title} />}
      {title && <meta name="twitter:title" content={title} />}
      {metaDescription && <meta name="twitter:description" content={metaDescription} />}
      {keywordsString && <meta name="keywords" content={keywordsString} />}
      <meta name="twitter:url" content={fullUrl} />
      <meta name="twitter:image" content={imageUrl} />
      <script type="application/ld+json">
        {JSON.stringify(structuredData)}
      </script>
    </Head>
  );
}
