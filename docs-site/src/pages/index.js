import React from 'react';
import Layout from '@theme/Layout';
import Link from '@docusaurus/Link';
import CodeBlock from '@theme/CodeBlock';
import ThemedImage from '@theme/ThemedImage';
import useBaseUrl from '@docusaurus/useBaseUrl';
import SEOHead from '@site/src/components/SEOHead';
import styles from './index.module.css';

// Verbatim (trimmed) from examples/ecommerce/app/catalog/models.go:106-125,
// examples/ecommerce/app/catalog/api.go:29,37-41, and
// examples/ecommerce/app/catalog/admin.go:137-148.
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
\tListDisplay: []admin.Field{BrandFieldsInstance.Name, BrandFieldsInstance.Slug, BrandFieldsInstance.IsActive},
\tListFilter:  []admin.Field{BrandFieldsInstance.IsActive},
})`;

const DOC_SECTIONS = [
  {
    title: 'Models and data',
    description:
      'Declare fields, relations, indexes and hooks in Go; generate typed managers and SQL migrations.',
    to: '/docs/models',
  },
  {
    title: 'REST API',
    description:
      'Mount CRUD ViewSets with serializers, pagination, throttling, content negotiation and OpenAPI 3.0 output.',
    to: '/docs/api/overview',
  },
  {
    title: 'Admin',
    description:
      'Register models to expose an embedded React admin with filters, bulk actions, change history and extensions.',
    to: '/docs/admin/overview',
  },
  {
    title: 'Users and security',
    description:
      'Built-in user models, bcrypt passwords, JWT and session auth, CSRF protection and production secret checks.',
    to: '/docs/identity',
  },
  {
    title: 'Server and operations',
    description:
      'Chi-based HTTP server with graceful shutdown, structured logging, health checks and transactional operations.',
    to: '/docs/server/overview',
  },
  {
    title: 'Reference',
    description:
      'Field builders, QuerySet methods, Manager operations, hooks and CLI commands.',
    to: '/docs/reference/fields',
  },
  {
    title: 'Project status',
    description:
      'What CI tests on PostgreSQL and SQLite, and which features are partial or planned.',
    to: '/docs/status',
  },
  {
    title: 'AI agents',
    description:
      'Agent Skills under skills/ and machine-readable llms.txt generated from the docs.',
    to: '/docs/ai-skills',
  },
];

export default function Home() {
  const logoLight = useBaseUrl('/img/brand/gosaz-horizontal-light.svg');
  const logoDark = useBaseUrl('/img/brand/gosaz-horizontal-dark.svg');
  const adminLight = useBaseUrl('/img/admin-products.png');
  const adminDark = useBaseUrl('/img/admin-products-dark.png');

  return (
    <>
      <SEOHead
        title="Gosaz"
        description="Define a model once. Get migrations, a REST API and an admin panel."
        keywords={[
          'go web framework',
          'go orm',
          'go migrations',
          'go rest api',
          'go admin panel',
        ]}
        url="/"
      />
      <Layout
        title="Gosaz"
        description="Define a model once. Get migrations, a REST API and an admin panel.">
        <header className={styles.hero}>
          <div className={styles.container}>
            <ThemedImage
              className={styles.heroLogo}
              alt="Gosaz"
              sources={{light: logoLight, dark: logoDark}}
              width={240}
              height={70}
            />
            <h1 className={styles.heroTitle}>
              Define a model once. Get migrations, a REST API and an admin panel.
            </h1>
            <p className={styles.heroStatus}>
              Gosaz is a Go web framework. It is{' '}
              <Link to="/docs/status">pre-1.0</Link> (v0.5): APIs can still change.
            </p>
            <div className={styles.heroActions}>
              <Link className={styles.btnPrimary} to="/docs/installation">
                Get started
              </Link>
              <Link className={styles.btnSecondary} href="https://github.com/gosaz-dev/gosaz">
                GitHub
              </Link>
            </div>
          </div>
        </header>

        <main className={styles.main}>
          <section className={styles.exampleSection}>
            <div className={styles.container}>
              <div className={styles.codeWrap}>
                <CodeBlock language="go" title="app/catalog">
                  {MODEL_SAMPLE}
                </CodeBlock>
              </div>
              <figure className={styles.screenshotFigure}>
                <ThemedImage
                  className={styles.adminShot}
                  alt="Gosaz admin panel showing the product list from the ecommerce example"
                  sources={{light: adminLight, dark: adminDark}}
                  width={1800}
                  height={1075}
                  loading="lazy"
                />
                <figcaption className={styles.screenshotCaption}>
                  Embedded admin UI rendered from models in examples/ecommerce.
                </figcaption>
              </figure>
            </div>
          </section>

          <section className={styles.docsSection}>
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
    </>
  );
}
