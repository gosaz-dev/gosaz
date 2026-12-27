import React from 'react';
import Head from '@docusaurus/Head';
import useDocusaurusContext from '@docusaurus/useDocusaurusContext';
import {useDoc} from '@docusaurus/plugin-content-docs/client';
import DocItemMetadata from '@theme-original/DocItem/Metadata';

/**
 * Wraps the default Docusaurus DocItem/Metadata to add TechArticle JSON-LD
 * and explicit Twitter title/description tags to every documentation page.
 */
export default function DocItemMetadataWrapper(props) {
  const {siteConfig} = useDocusaurusContext();
  const {metadata, frontMatter} = useDoc();

  const siteBaseUrl = `${siteConfig.url}${siteConfig.baseUrl}`;
  const normalizedBaseUrl = siteBaseUrl.endsWith('/')
    ? siteBaseUrl.slice(0, -1)
    : siteBaseUrl;
  const pageUrl = `${siteConfig.url}${metadata.permalink}`;
  const pageTitle = metadata.title
    ? `${metadata.title} | ${siteConfig.title}`
    : siteConfig.title;
  const description = metadata.description || siteConfig.tagline;
  const keywords = Array.isArray(frontMatter.keywords)
    ? frontMatter.keywords.join(', ')
    : frontMatter.keywords;

  const articleLd = {
    '@context': 'https://schema.org',
    '@type': 'TechArticle',
    headline: metadata.title,
    description,
    url: pageUrl,
    inLanguage: 'en',
    image: `${normalizedBaseUrl}/social-card.png`,
    mainEntityOfPage: {
      '@type': 'WebPage',
      '@id': pageUrl,
    },
    isPartOf: {
      '@id': `${normalizedBaseUrl}/#website`,
    },
    publisher: {
      '@id': `${normalizedBaseUrl}/#organization`,
    },
    about: {
      '@type': 'SoftwareApplication',
      name: 'Gosaz',
      applicationCategory: 'DeveloperApplication',
      url: `${normalizedBaseUrl}/`,
    },
    ...(keywords ? {keywords} : {}),
  };

  return (
    <>
      <DocItemMetadata {...props} />
      <Head>
        <meta name="twitter:title" content={pageTitle} />
        <meta name="twitter:description" content={description} />
        <meta name="twitter:url" content={pageUrl} />
        <script type="application/ld+json">{JSON.stringify(articleLd)}</script>
      </Head>
    </>
  );
}
