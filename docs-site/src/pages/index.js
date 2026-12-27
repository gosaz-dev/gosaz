import React from 'react';
import Layout from '@theme/Layout';
import Link from '@docusaurus/Link';
import CodeBlock from '@theme/CodeBlock';
import ThemedImage from '@theme/ThemedImage';
import useBaseUrl from '@docusaurus/useBaseUrl';
import useDocusaurusContext from '@docusaurus/useDocusaurusContext';
import SEOHead from '@site/src/components/SEOHead';
import styles from './index.module.css';

// Sample model, ViewSet, and admin config matching the ecommerce reference app.
const MODEL_SAMPLE = `type Brand struct {
\tBrandGenerated
}

func (Brand) Fields() []schema.Field {
\treturn []schema.Field{
\t\tschema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
\t\tschema.StringField("name", schema.Required(), schema.MaxLength(200), schema.Unique()),
\t\tschema.StringField("slug", schema.Required(), schema.MaxLength(200), schema.Unique()),
\t\tschema.BoolField("is_active", schema.Default(true)),
\t\tschema.TimeField("created_at", schema.AutoNowAdd()),
\t}
}

router.Register("brands", &api.ViewSetConfig{
\tModel:      &Brand{},
\tQueryset:   BrandObjects,
\tSerializer: api.NewBaseSerializer(nil),
})

admin.Register(&admin.Config[Brand]{
\tListDisplay: []admin.Field[Brand]{BrandFields.Name, BrandFields.Slug, BrandFields.IsActive},
\tListFilter:  []admin.Field[Brand]{BrandFields.IsActive},
})`;

const DOC_SECTIONS = [
  {
    title: 'Models, ORM and migrations',
    description:
      'Declare fields, relations, indexes and hooks in Go; generate typed ORM managers and SQL migrations.',
    to: '/docs/models',
  },
  {
    title: 'REST API',
    description:
      'Mount DRF-style CRUD ViewSets with serializers, pagination, throttling, filtering and OpenAPI 3.0 output.',
    to: '/docs/api/overview',
  },
  {
    title: 'Admin panel',
    description:
      'Register models to expose an embedded React admin with filters, bulk actions, change history and extensions.',
    to: '/docs/admin/overview',
  },
  {
    title: 'Identity and security',
    description:
      'Built-in user models, bcrypt passwords, JWT and session auth, CSRF protection and production secret checks.',
    to: '/docs/identity',
  },
  {
    title: 'Server and operations',
    description:
      'Chi-based Go HTTP server with graceful shutdown, structured logging, health checks and transactional operations.',
    to: '/docs/server/overview',
  },
  {
    title: 'API and CLI reference',
    description:
      'Field builders, QuerySet methods, Manager operations, hooks and saz CLI commands.',
    to: '/docs/reference/fields',
  },
  {
    title: 'Project status',
    description:
      'What CI tests on PostgreSQL 15 and SQLite, and which features are partial or planned.',
    to: '/docs/status',
  },
  {
    title: 'AI agents',
    description:
      'Agent Skills under skills/ and machine-readable llms.txt generated from the docs.',
    to: '/docs/ai-skills',
  },
];

const HOME_TITLE = 'Gosaz | Go Web Framework for ORM, Migrations, REST API & Admin';
const HOME_DESCRIPTION =
  'Schema-first Go web framework. Define models once in Go for PostgreSQL migrations, typed ORM queries, DRF-style REST APIs, and an embedded React admin.';

export default function Home() {
  const {siteConfig} = useDocusaurusContext();
  const releaseVersion = siteConfig.customFields?.releaseVersion || 'v0.7.0';
  const logoLight = useBaseUrl('/img/brand/gosaz-horizontal-light.svg');
  const logoDark = useBaseUrl('/img/brand/gosaz-horizontal-dark.svg');
  const adminLight = useBaseUrl('/img/admin-products.png');
  const adminDark = useBaseUrl('/img/admin-products-dark.png');

  return (
    <Layout title={HOME_TITLE} description={HOME_DESCRIPTION}>
      <SEOHead
        title={HOME_TITLE}
        description={HOME_DESCRIPTION}
        keywords={[
          'gosaz',
          'go web framework',
          'golang web framework',
          'django for go',
          'go orm',
          'go sql migrations',
          'go rest api framework',
          'go admin panel',
          'postgresql go',
        ]}
        url="/"
      />
      <header className={styles.hero}>
        <div className={styles.container}>
          <ThemedImage
            className={styles.heroLogo}
            alt="Gosaz Go web framework"
            sources={{light: logoLight, dark: logoDark}}
            width={240}
            height={70}
          />
          <h1 className={styles.heroTitle}>
            Define a model once. Get migrations, a REST API and an admin panel.
          </h1>
          <p className={styles.heroStatus}>
            Gosaz is a schema-first Go web framework for PostgreSQL and SQLite,
            with a typed ORM, SQL migrations, ViewSets and an embedded React
            admin. It is <Link to="/docs/status">pre-1.0</Link> ({releaseVersion}):
            APIs can still change.
          </p>
          <div className={styles.heroActions}>
            <Link className={styles.btnPrimary} to="/docs/installation">
              Get started
            </Link>
            <Link className={styles.btnSecondary} to="/docs/tutorial">
              Tutorial
            </Link>
            <Link className={styles.btnSecondary} href="https://github.com/gosaz-dev/gosaz">
              GitHub
            </Link>
          </div>
        </div>
      </header>

      <main className={styles.main}>
        <section
          className={styles.exampleSection}
          aria-label="Go model, REST ViewSet, and admin panel example">
          <div className={styles.container}>
            <div className={styles.codeWrap}>
              <CodeBlock language="go" title="app/catalog">
                {MODEL_SAMPLE}
              </CodeBlock>
            </div>
            <figure className={styles.screenshotFigure}>
              <ThemedImage
                className={styles.adminShot}
                alt="Gosaz embedded React admin panel listing products with filters and search"
                sources={{light: adminLight, dark: adminDark}}
                width={1800}
                height={1075}
                loading="lazy"
              />
              <figcaption className={styles.screenshotCaption}>
                Embedded admin UI rendered from models in the{' '}
                <Link href="https://github.com/gosaz-dev/ecommerce-example">
                  ecommerce example
                </Link>
                .
              </figcaption>
            </figure>
          </div>
        </section>

        <section className={styles.docsSection} aria-label="Documentation sections">
          <div className={styles.container}>
            <div className={styles.docsGrid}>
              {DOC_SECTIONS.map((section) => (
                <Link key={section.title} to={section.to} className={styles.docCard}>
                  <h2 className={styles.docCardTitle}>{section.title}</h2>
                  <p className={styles.docCardDesc}>{section.description}</p>
                </Link>
              ))}
            </div>
          </div>
        </section>
      </main>
    </Layout>
  );
}
