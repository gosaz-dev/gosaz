package orm

import (
	"context"
	"database/sql"
	"fmt"
	"reflect"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/db/dialect"
	"github.com/gosaz-dev/gosaz/errors"
	"github.com/gosaz-dev/gosaz/schema"
)

// managerConn holds either a *db.DB or a *db.Tx and is immutable once published.
type managerConn struct {
	db *db.DB
	tx *db.Tx
}

var defaultConn atomic.Pointer[managerConn]

// SetDefaultDB sets the process-wide database for unbound managers.
// Passing nil clears the default. The caller owns the database's lifetime.
func SetDefaultDB(database *db.DB) {
	if database == nil {
		defaultConn.Store(nil)
		return
	}
	defaultConn.Store(&managerConn{db: database})
}

// DefaultDB returns the process-wide database, or nil if it is unset.
func DefaultDB() *db.DB {
	if conn := defaultConn.Load(); conn != nil {
		return conn.db
	}
	return nil
}

func (c *managerConn) isSet() bool {
	return c != nil && (c.db != nil || c.tx != nil)
}

func (c *managerConn) dbtx() (DBTX, error) {
	if c == nil {
		return nil, fmt.Errorf("database connection not set")
	}
	if c.tx != nil {
		return GetDBTX(c.tx)
	}
	if c.db != nil {
		return GetDBTX(c.db)
	}
	return nil, fmt.Errorf("database connection not set")
}

func (c *managerConn) dialect() (dialect.Dialect, error) {
	if c == nil {
		return nil, fmt.Errorf("database connection not set")
	}
	if c.tx != nil {
		return GetDialect(c.tx)
	}
	if c.db != nil {
		return GetDialect(c.db)
	}
	return nil, fmt.Errorf("database connection not set")
}

// executionQuery returns the active execution handle and SQL rebound for its
// driver. Keeping connection selection and placeholder handling together
// ensures transaction-bound raw queries use the transaction too.
func (c *managerConn) executionQuery(query string) (DBTX, string, error) {
	dbtx, err := c.dbtx()
	if err != nil {
		return nil, "", err
	}
	if c.tx != nil {
		return dbtx, c.tx.RebindPlaceholders(query), nil
	}
	return dbtx, c.db.RebindPlaceholders(query), nil
}

func (c *managerConn) raw() any {
	if !c.isSet() {
		return nil
	}
	if c.tx != nil {
		return c.tx
	}
	return c.db
}

// Manager provides type-safe CRUD operations. It must not be copied after first use.
type Manager[T any] struct {
	tableName string
	schema    *ModelSchema
	db        atomic.Pointer[managerConn]
}

// NewManager creates a new manager
func NewManager[T any](tableName string) (*Manager[T], error) {
	schema, err := GetModelSchema[T]()
	if err != nil {
		return nil, err
	}

	if tableName == "" {
		tableName = schema.TableName
	}

	return &Manager[T]{
		tableName: tableName,
		schema:    schema,
	}, nil
}

// MustNewManager creates a manager or panics when the model schema is invalid.
func MustNewManager[T any](tableName string) *Manager[T] {
	manager, err := NewManager[T](tableName)
	if err != nil {
		modelType := reflect.TypeOf((*T)(nil)).Elem()
		panic(fmt.Errorf("failed to create manager for %s: %w", modelType, err))
	}
	return manager
}

// NewManagerWithDB creates a new manager with a database connection.
// Returns a ConfigurationError if the database connection is nil.
func NewManagerWithDB[T any](tableName string, db *db.DB) (*Manager[T], error) {
	if db == nil {
		return nil, errors.NewConfigurationError("database connection is required", "db")
	}

	manager, err := NewManager[T](tableName)
	if err != nil {
		return nil, err
	}

	manager.SetDB(db)
	return manager, nil
}

// SetDB sets the shared database binding for future operations. Passing nil
// clears the binding so the manager uses DefaultDB. Use WithDB to bind a copy.
func (m *Manager[T]) SetDB(database *db.DB) {
	if database == nil {
		m.db.Store(nil)
		return
	}
	m.db.Store(&managerConn{db: database})
}

// WithDB returns a copy bound to database, leaving the receiver's binding
// unchanged. A nil database returns an unbound copy that uses DefaultDB.
func (m *Manager[T]) WithDB(database *db.DB) *Manager[T] {
	bound := &Manager[T]{tableName: m.tableName, schema: m.schema}
	bound.SetDB(database)
	return bound
}

// WithTx returns a copy bound to tx. Manager and QuerySet operations, including
// RawQuery and RawExec, execute on that transaction. They see its uncommitted
// writes, and use after the transaction ends returns the driver's transaction
// completion error.
func (m *Manager[T]) WithTx(tx *db.Tx) *Manager[T] {
	bound := &Manager[T]{tableName: m.tableName, schema: m.schema}
	bound.db.Store(&managerConn{tx: tx})
	return bound
}

// Database returns the manager's explicit database or DefaultDB. It returns
// nil when the manager is bound to a transaction or has no available database.
func (m *Manager[T]) Database() *db.DB {
	conn := m.connection()
	if conn == nil || conn.tx != nil {
		return nil
	}
	return conn.db
}

// RawQuery executes a parameterized SQL query through the manager's database
// connection. When the manager is bound with WithTx, the query runs on that
// transaction and uses its dialect's placeholders. Data values should be
// passed through args rather than interpolated into query text.
func (m *Manager[T]) RawQuery(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	conn := m.connection()
	if !conn.isSet() {
		return nil, m.missingDatabaseError()
	}
	dbtx, query, err := conn.executionQuery(query)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare raw query: %w", err)
	}
	return dbtx.QueryContext(ctx, query, args...)
}

// RawExec executes a parameterized SQL statement through the manager's
// database connection. When the manager is bound with WithTx, the statement
// runs on that transaction and uses its dialect's placeholders. Data values
// should be passed through args rather than interpolated into query text.
func (m *Manager[T]) RawExec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	conn := m.connection()
	if !conn.isSet() {
		return nil, m.missingDatabaseError()
	}
	dbtx, query, err := conn.executionQuery(query)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare raw statement: %w", err)
	}
	return dbtx.ExecContext(ctx, query, args...)
}

func (m *Manager[T]) connection() *managerConn {
	if m == nil {
		return nil
	}
	if conn := m.db.Load(); conn != nil {
		return conn
	}
	return defaultConn.Load()
}

func (m *Manager[T]) missingDatabaseError() error {
	if m == nil {
		return errors.NewConfigurationError("orm: cannot use a nil manager; initialize it with orm.NewManager", "db")
	}
	return noDatabaseError(m.schema, m.tableName)
}

func noDatabaseError(schema *ModelSchema, table string) error {
	return errors.NewConfigurationError(fmt.Sprintf(
		"orm: no database for %s (%s): call orm.SetDefaultDB(database) at startup or bind the manager with WithDB",
		schema.GetModelName(), table,
	), "db")
}

// GetModelSchema exposes the manager's immutable model metadata to API filters.
func (m *Manager[T]) GetModelSchema() *ModelSchema {
	if m == nil {
		return nil
	}
	return m.schema
}

// FieldAccessor returns a field accessor for type-safe field operations.
func (m *Manager[T]) FieldAccessor() (*FieldAccessor[T], error) {
	return NewFieldAccessor[T]()
}

// GetFieldAccessor returns a field accessor for this model.
// Deprecated: Use FieldAccessor() instead.
func (m *Manager[T]) GetFieldAccessor() (*FieldAccessor[T], error) {
	return m.FieldAccessor()
}

// QuerySet returns a fresh, unconstrained queryset for the manager's model,
// capturing the manager's effective database connection. It allows view layers to
// apply Offset/Limit through the queryset instead of loading all rows via the
// manager's All/Count helpers.
func (m *Manager[T]) QuerySet() QuerySet[T] {
	conn := m.connection()
	qs, err := newQuerySet[T](m.tableName, conn)
	if err != nil {
		return &BaseQuerySet[T]{table: m.tableName, db: conn.raw(), err: err}
	}
	return qs
}

// Filter returns a QuerySet for filtering
func (m *Manager[T]) Filter(expr Expression) (QuerySet[T], error) {
	qs, err := newQuerySet[T](m.tableName, m.connection())
	if err != nil {
		return nil, err
	}
	return qs.Filter(expr), nil
}

// Exclude returns a fresh queryset that omits rows matching expr.
func (m *Manager[T]) Exclude(expr Expression) QuerySet[T] {
	return m.QuerySet().Exclude(expr)
}

// OrderBy returns a fresh queryset ordered by the given fields.
func (m *Manager[T]) OrderBy(fields ...any) QuerySet[T] {
	return m.QuerySet().OrderBy(fields...)
}

// SelectRelated returns a fresh queryset that eager loads the given relations.
func (m *Manager[T]) SelectRelated(relations ...any) QuerySet[T] {
	return m.QuerySet().SelectRelated(relations...)
}

// Get retrieves a single model instance by its primary key ID.
func (m *Manager[T]) Get(ctx context.Context, id int64) (*T, error) {
	conn := m.connection()
	if !conn.isSet() {
		return nil, m.missingDatabaseError()
	}

	// Prefer schema primary key if available.
	idFieldName := m.schema.PrimaryKey
	if idFieldName == "" {
		// Try common ID variants.
		for _, candidate := range []string{"id", "ID", "Id"} {
			if m.schema.GetField(candidate) != nil {
				idFieldName = candidate
				break
			}
		}
	}
	if idFieldName == "" {
		return nil, fmt.Errorf("primary key field not found for %s", m.tableName)
	}

	qs, err := newQuerySet[T](m.tableName, conn)
	if err != nil {
		return nil, err
	}

	return qs.Filter(F(idFieldName).Eq(id)).Get(ctx)
}

// All returns all model instances
func (m *Manager[T]) All(ctx context.Context) ([]*T, error) {
	qs, err := newQuerySet[T](m.tableName, m.connection())
	if err != nil {
		return nil, err
	}

	return qs.All(ctx)
}

// Count returns the number of model instances
func (m *Manager[T]) Count(ctx context.Context) (int64, error) {
	qs, err := newQuerySet[T](m.tableName, m.connection())
	if err != nil {
		return 0, err
	}

	return qs.Count(ctx)
}

func (c *managerConn) placeholderFunc() func(int) string {
	if d, err := c.dialect(); err == nil && d != nil {
		return d.Placeholder
	}
	return defaultPlaceholder
}

// Create creates a new model instance
func (m *Manager[T]) Create(ctx context.Context, instance *T) error {
	validationCompleted := modelValidationCompleted(ctx)
	ctx = withoutModelValidationCompleted(ctx)

	conn := m.connection()
	if !conn.isSet() {
		return m.missingDatabaseError()
	}
	if m.schema != nil {
		if f := m.schema.GetField(m.primaryKeyColumn()); f != nil && f.Type != nil && !isIntKind(f.Type.Kind()) {
			return errors.NewNotImplementedError("non-integer primary keys")
		}
	}
	if !m.canSetID(instance) {
		return fmt.Errorf("cannot set primary key %s on %T", m.primaryKeyColumn(), instance)
	}

	if err := m.runHooks(ctx, instance, "BeforeCreate"); err != nil {
		return err
	}
	if err := m.runHooks(ctx, instance, "BeforeSave"); err != nil {
		return err
	}
	if err := m.validateForPersistence(instance, validationCompleted, true); err != nil {
		return err
	}

	// Build and execute INSERT
	ph := conn.placeholderFunc()
	sql, args, _, err := BuildInsertSQLForPK(instance, m.tableName, m.primaryKeyColumn(), ph)
	if err != nil {
		return fmt.Errorf("failed to build insert SQL: %w", err)
	}

	dbtx, err := conn.dbtx()
	if err != nil {
		return fmt.Errorf("failed to get database handle: %w", err)
	}
	d, _ := conn.dialect()

	id, err := ExecuteInsertTx(ctx, dbtx, d, sql, args)
	if err != nil {
		return err
	}

	if err := m.setID(instance, id); err != nil {
		return err
	}

	if err := m.runHooks(ctx, instance, "AfterCreate"); err != nil {
		return err
	}
	return m.runHooks(ctx, instance, "AfterSave")
}

func (m *Manager[T]) prepareBulkInstances(ctx context.Context, instances []*T) error {
	for _, instance := range instances {
		if err := m.runHooks(ctx, instance, "BeforeCreate"); err != nil {
			return err
		}
		if err := m.runHooks(ctx, instance, "BeforeSave"); err != nil {
			return err
		}
		if err := m.validate(instance, true); err != nil {
			return err
		}
	}
	return nil
}

func (m *Manager[T]) finalizeBulkInstances(ctx context.Context, instances []*T) error {
	for _, instance := range instances {
		if err := m.runHooks(ctx, instance, "AfterCreate"); err != nil {
			return err
		}
		if err := m.runHooks(ctx, instance, "AfterSave"); err != nil {
			return err
		}
	}
	return nil
}

// BulkCreate creates multiple model instances efficiently using a single INSERT statement
func (m *Manager[T]) BulkCreate(ctx context.Context, instances []*T) error {
	conn := m.connection()
	if !conn.isSet() {
		return m.missingDatabaseError()
	}
	if len(instances) == 0 {
		return nil
	}
	if err := m.prepareBulkInstances(ctx, instances); err != nil {
		return err
	}

	// Convert []*T to []interface{}
	instancesInterface := make([]interface{}, len(instances))
	for i, instance := range instances {
		instancesInterface[i] = instance
	}

	// Build and execute bulk INSERT
	ph := conn.placeholderFunc()
	if _, _, columns, buildErr := BuildInsertSQLForPK(instancesInterface[0], m.tableName, m.primaryKeyColumn(), ph); buildErr == nil && len(columns) == 0 {
		// Every column is left to the database: there is no multi-row
		// statement for default-only rows, so insert them one at a time.
		return m.bulkCreateDefaultRows(ctx, conn, instances)
	}
	sql, args, _, err := BuildBulkInsertSQLForPK(instancesInterface, m.tableName, m.primaryKeyColumn(), ph)
	if err != nil {
		return fmt.Errorf("failed to build bulk insert SQL: %w", err)
	}

	dbtx, err := conn.dbtx()
	if err != nil {
		return fmt.Errorf("failed to get database handle: %w", err)
	}
	d, _ := conn.dialect()

	ids, err := ExecuteBulkInsertTx(ctx, dbtx, d, sql, args)
	if err != nil {
		return err
	}

	// Set IDs
	for i, instance := range instances {
		if i < len(ids) {
			if err := m.setID(instance, ids[i]); err != nil {
				return err
			}
		}
	}

	return m.finalizeBulkInstances(ctx, instances)
}

// Update updates an existing model instance
func (m *Manager[T]) Update(ctx context.Context, instance *T) error {
	validationCompleted := modelValidationCompleted(ctx)
	ctx = withoutModelValidationCompleted(ctx)

	conn := m.connection()
	if !conn.isSet() {
		return m.missingDatabaseError()
	}

	id, err := m.getID(instance)
	if err != nil {
		return err
	}
	if id == 0 {
		return errors.NewInvalidInputError("id", "ID must be non-zero for update")
	}

	if err := m.runHooks(ctx, instance, "BeforeUpdate"); err != nil {
		return err
	}
	if err := m.runHooks(ctx, instance, "BeforeSave"); err != nil {
		return err
	}
	// AutoNow fields record the time of every save: set them on the struct,
	// which BuildUpdateSQL then writes, so the caller sees the stored value.
	touchAutoNow(instance, time.Now().UTC())
	if err := m.validateForPersistence(instance, validationCompleted, false); err != nil {
		return err
	}

	pkColumn := m.primaryKeyColumn()
	ph := conn.placeholderFunc()
	sql, args, err := BuildUpdateSQL(instance, m.tableName, pkColumn, ph)
	if err != nil {
		return fmt.Errorf("failed to build update SQL: %w", err)
	}

	dbtx, err := conn.dbtx()
	if err != nil {
		return fmt.Errorf("failed to get database handle: %w", err)
	}
	d, _ := conn.dialect()

	rowsAffected, err := ExecuteUpdateTx(ctx, dbtx, d, sql, args)
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.NewNotFoundError("model", id)
	}

	if err := m.runHooks(ctx, instance, "AfterUpdate"); err != nil {
		return err
	}
	return m.runHooks(ctx, instance, "AfterSave")
}

// Save saves a model (create or update)
func (m *Manager[T]) Save(ctx context.Context, instance *T) error {
	id, _ := m.getID(instance)
	if id != 0 {
		return m.Update(ctx, instance)
	}
	return m.Create(ctx, instance)
}

// Delete deletes a model instance
func (m *Manager[T]) Delete(ctx context.Context, instance *T) error {
	conn := m.connection()
	if !conn.isSet() {
		return m.missingDatabaseError()
	}

	id, err := m.getID(instance)
	if err != nil {
		return err
	}
	if id == 0 {
		return errors.NewInvalidInputError("id", "ID must be non-zero for delete")
	}

	if err := m.runHooks(ctx, instance, "BeforeDelete"); err != nil {
		return err
	}

	pkColumn := m.primaryKeyColumn()
	ph := conn.placeholderFunc()
	sql, args := BuildDeleteSQL(m.tableName, pkColumn, id, ph)

	dbtx, err := conn.dbtx()
	if err != nil {
		return fmt.Errorf("failed to get database handle: %w", err)
	}
	d, _ := conn.dialect()

	rowsAffected, err := ExecuteDeleteTx(ctx, dbtx, d, sql, args)
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.NewNotFoundError("model", id)
	}

	return m.runHooks(ctx, instance, "AfterDelete")
}

// UpdateFields updates specific fields type-safely
func (m *Manager[T]) UpdateFields(ctx context.Context, id int64, updates UpdateMap) error {
	conn := m.connection()
	if !conn.isSet() {
		return m.missingDatabaseError()
	}

	// Validate all fields exist
	for fieldName := range updates {
		fieldInfo := m.schema.GetField(fieldName)
		if fieldInfo == nil {
			return fmt.Errorf("field %s not found", fieldName)
		}
	}

	// Resolve primary key field without relying on typed FieldFor, which can
	// panic when models don't expose the expected "ID" Go field name.
	idFieldName := m.schema.PrimaryKey
	if idFieldName == "" {
		for _, candidate := range []string{"id", "ID", "Id"} {
			if m.schema.GetField(candidate) != nil {
				idFieldName = candidate
				break
			}
		}
	}
	if idFieldName == "" {
		return fmt.Errorf("primary key field not found for %s", m.tableName)
	}

	qs, err := newQuerySet[T](m.tableName, conn)
	if err != nil {
		return err
	}

	ub, err := qs.Filter(F(idFieldName).Eq(id)).UpdateBuilder()
	if err != nil {
		return err
	}

	for fieldName, value := range updates {
		ub.updates[fieldName] = value
	}
	// UpdateFields saves part of one instance (the admin edit path), so it
	// refreshes AutoNow fields the caller did not set, like Update does.
	// QuerySet.Update stays a plain bulk UPDATE and leaves them alone.
	now := time.Now().UTC()
	for _, name := range m.autoNowFieldNames() {
		if !updateMapSetsField(m.schema, updates, name) {
			ub.updates[name] = now
		}
	}

	_, err = ub.Execute(ctx)
	return err
}

// New returns a new instance with every schema Default applied, the Go
// counterpart of constructing a Django model. Create writes the values an
// instance holds, including false, 0 and "", so build instances with New
// when a field's default should apply unless the caller changes it.
func (m *Manager[T]) New() (*T, error) {
	instance := new(T)
	if _, ok := any(instance).(schema.Schema); !ok {
		return instance, nil
	}
	if err := ApplyDefaults(instance); err != nil {
		return nil, err
	}
	return instance, nil
}

// autoNowFieldNames returns the schema names of T's AutoNow fields.
func (m *Manager[T]) autoNowFieldNames() []string {
	var zero T
	schemaInstance, ok := any(&zero).(schema.Schema)
	if !ok {
		return nil
	}
	var names []string
	for _, field := range schema.FieldsOf(schemaInstance) {
		if field.AutoNow {
			names = append(names, field.Name)
		}
	}
	return names
}

// updateMapSetsField reports whether updates already names the schema field
// fieldName, by field name, column or alias.
func updateMapSetsField(ms *ModelSchema, updates UpdateMap, fieldName string) bool {
	target := ms.GetField(fieldName)
	for key := range updates {
		if strings.EqualFold(key, fieldName) {
			return true
		}
		if target != nil && ms.GetField(key) == target {
			return true
		}
	}
	return false
}

// primaryKeyColumn returns the database column name for the primary key.
// It uses the schema's PrimaryKey if set, otherwise falls back to common
// ID field name variants.
func (m *Manager[T]) primaryKeyColumn() string {
	if m.schema.PrimaryKey != "" {
		return m.schema.PrimaryKey
	}
	for _, candidate := range []string{"id", "ID", "Id"} {
		if m.schema.GetField(candidate) != nil {
			return candidate
		}
	}
	return "id" // ultimate fallback
}

// Helper methods

func (m *Manager[T]) getID(instance *T) (int64, error) {
	if modelWithID, ok := any(instance).(ModelWithID); ok {
		return modelWithID.GetID(), nil
	}

	var idValue interface{}
	var err error
	if modelSchema, ok := any(instance).(schema.Schema); ok {
		for _, field := range schema.FieldsOf(modelSchema) {
			if field.PrimaryKey {
				idValue, err = getSchemaFieldValue(instance, field)
				break
			}
		}
	}
	if idValue == nil && err == nil {
		idValue, err = GetIDValue(instance, "id")
	}
	if err != nil {
		return 0, fmt.Errorf("failed to get ID: %w", err)
	}

	if id, ok := idValue.(int64); ok {
		return id, nil
	}
	return 0, fmt.Errorf("ID must be int64, got %T", idValue)
}

func isIntKind(k reflect.Kind) bool {
	return (k >= reflect.Int && k <= reflect.Int64) || (k >= reflect.Uint && k <= reflect.Uint64)
}

func (m *Manager[T]) setID(instance *T, id int64) error {
	if modelWithID, ok := any(instance).(ModelWithID); ok {
		modelWithID.SetID(id)
		return nil
	}

	pkCol := m.primaryKeyColumn()
	instanceValue := reflect.ValueOf(instance)
	if !instanceValue.IsValid() || instanceValue.IsNil() {
		return fmt.Errorf("cannot set primary key %s on %T", pkCol, instance)
	}
	instanceValue = instanceValue.Elem()
	for _, name := range m.primaryKeyFieldCandidates() {
		if setIntField(instanceValue, name, id) {
			return nil
		}
	}
	return fmt.Errorf("cannot set primary key %s on %T", pkCol, instance)
}

func (m *Manager[T]) primaryKeyFieldCandidates() []string {
	pkCol := m.primaryKeyColumn()
	candidates := make([]string, 0, 4)
	if m.schema != nil {
		if f := m.schema.GetField(pkCol); f != nil {
			if f.StructFieldName != "" {
				candidates = append(candidates, f.StructFieldName)
			} else if f.Name != "" {
				candidates = append(candidates, f.Name)
			}
		}
	}
	candidates = append(candidates, "ID", "Id", "id")
	return candidates
}

func (m *Manager[T]) canSetID(instance *T) bool {
	if _, ok := any(instance).(ModelWithID); ok {
		return true
	}
	instanceValue := reflect.ValueOf(instance)
	if !instanceValue.IsValid() || instanceValue.IsNil() {
		return false
	}
	instanceValue = instanceValue.Elem()
	for _, name := range m.primaryKeyFieldCandidates() {
		if canSetIntField(instanceValue, name) {
			return true
		}
	}
	return false
}

func canSetIntField(val reflect.Value, targetName string) bool {
	if val.Kind() == reflect.Ptr {
		if val.IsNil() {
			return false
		}
		val = val.Elem()
	}
	if val.Kind() != reflect.Struct {
		return false
	}
	t := val.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldValue := val.Field(i)
		if field.Anonymous {
			if canSetIntField(fieldValue, targetName) {
				return true
			}
			continue
		}
		if field.Name == targetName && fieldValue.CanSet() && isIntKind(fieldValue.Kind()) {
			return true
		}
	}
	return false
}

func setIntField(val reflect.Value, targetName string, id int64) bool {
	if val.Kind() == reflect.Ptr {
		if val.IsNil() {
			return false
		}
		val = val.Elem()
	}
	if val.Kind() != reflect.Struct {
		return false
	}
	t := val.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldValue := val.Field(i)
		if field.Anonymous {
			if setIntField(fieldValue, targetName, id) {
				return true
			}
			continue
		}
		if field.Name == targetName && fieldValue.CanSet() && isIntKind(fieldValue.Kind()) {
			if fieldValue.Kind() >= reflect.Uint && fieldValue.Kind() <= reflect.Uint64 {
				fieldValue.SetUint(uint64(id))
			} else {
				fieldValue.SetInt(id)
			}
			return true
		}
	}
	return false
}

// validate runs the model's Clean hooks and constraint checks. creating marks
// an insert, where the database fills empty fields whose Default is a
// database function.
func (m *Manager[T]) validate(instance *T, creating bool) error {
	// 1. Run interface-based Clean method (defined directly on the struct)
	if validatable, ok := any(instance).(interface{ Clean() error }); ok {
		if err := validatable.Clean(); err != nil {
			return fmt.Errorf("validation failed: %w", err)
		}
	}

	// 2. Run schema-defined Clean hook (from Schema.Hooks())
	if s, ok := any(instance).(schema.Schema); ok {
		hooks := s.Hooks()
		if hooks != nil && hooks.Clean != nil {
			if err := hooks.Clean(instance); err != nil {
				return fmt.Errorf("schema validation failed: %w", err)
			}
		}
	}

	return m.validateConstraints(instance, creating)
}

func (m *Manager[T]) validateForPersistence(instance *T, validationCompleted, creating bool) error {
	if validationCompleted {
		return m.validateConstraints(instance, creating)
	}
	return m.validate(instance, creating)
}

func (m *Manager[T]) validateConstraints(instance *T, creating bool) error {
	// Run Validate() if the model implements it (e.g. from generated code).
	if validatable, ok := any(instance).(interface{ Validate() error }); ok {
		if err := validatable.Validate(); err != nil {
			return fmt.Errorf("model validation failed: %w", err)
		}
	}
	if s, ok := any(instance).(schema.Schema); ok && schemaConstraintValidator != nil {
		if err := schemaConstraintValidator(instance, ValidationFields(instance, schema.FieldsOf(s), creating)); err != nil {
			return fmt.Errorf("schema model validation failed: %w", err)
		}
	}

	return nil
}

func (m *Manager[T]) runHooks(ctx context.Context, instance *T, hookType string) error {
	// 1. Run interface-based hooks (methods defined directly on the model struct)
	var err error
	switch hookType {
	case "BeforeCreate":
		if h, ok := any(instance).(interface{ BeforeCreate(context.Context) error }); ok {
			err = h.BeforeCreate(ctx)
		}
	case "AfterCreate":
		if h, ok := any(instance).(interface{ AfterCreate(context.Context) error }); ok {
			err = h.AfterCreate(ctx)
		}
	case "BeforeUpdate":
		if h, ok := any(instance).(interface{ BeforeUpdate(context.Context) error }); ok {
			err = h.BeforeUpdate(ctx)
		}
	case "AfterUpdate":
		if h, ok := any(instance).(interface{ AfterUpdate(context.Context) error }); ok {
			err = h.AfterUpdate(ctx)
		}
	case "BeforeSave":
		if h, ok := any(instance).(interface{ BeforeSave(context.Context) error }); ok {
			err = h.BeforeSave(ctx)
		}
	case "AfterSave":
		if h, ok := any(instance).(interface{ AfterSave(context.Context) error }); ok {
			err = h.AfterSave(ctx)
		}
	case "BeforeDelete":
		if h, ok := any(instance).(interface{ BeforeDelete(context.Context) error }); ok {
			err = h.BeforeDelete(ctx)
		}
	case "AfterDelete":
		if h, ok := any(instance).(interface{ AfterDelete(context.Context) error }); ok {
			err = h.AfterDelete(ctx)
		}
	}

	if err != nil {
		return fmt.Errorf("%s hook failed: %w", hookType, err)
	}

	// 2. Run schema-defined hooks (functions returned by Schema.Hooks())
	if s, ok := any(instance).(schema.Schema); ok {
		hooks := s.Hooks()
		if hooks != nil {
			var schemaErr error
			switch hookType {
			case "BeforeCreate":
				if hooks.BeforeCreate != nil {
					schemaErr = hooks.BeforeCreate(ctx, instance)
				}
			case "AfterCreate":
				if hooks.AfterCreate != nil {
					schemaErr = hooks.AfterCreate(ctx, instance)
				}
			case "BeforeUpdate":
				if hooks.BeforeUpdate != nil {
					schemaErr = hooks.BeforeUpdate(ctx, instance)
				}
			case "AfterUpdate":
				if hooks.AfterUpdate != nil {
					schemaErr = hooks.AfterUpdate(ctx, instance)
				}
			case "BeforeSave":
				if hooks.BeforeSave != nil {
					schemaErr = hooks.BeforeSave(ctx, instance)
				}
			case "AfterSave":
				if hooks.AfterSave != nil {
					schemaErr = hooks.AfterSave(ctx, instance)
				}
			case "BeforeDelete":
				if hooks.BeforeDelete != nil {
					schemaErr = hooks.BeforeDelete(ctx, instance)
				}
			case "AfterDelete":
				if hooks.AfterDelete != nil {
					schemaErr = hooks.AfterDelete(ctx, instance)
				}
			}
			if schemaErr != nil {
				return fmt.Errorf("%s hook failed: %w", hookType, schemaErr)
			}
		}
	}

	return nil
}

// bulkCreateDefaultRows inserts rows whose columns are all left to the
// database (identity, database-function defaults), one INSERT per row.
func (m *Manager[T]) bulkCreateDefaultRows(ctx context.Context, conn *managerConn, instances []*T) error {
	dbtx, err := conn.dbtx()
	if err != nil {
		return fmt.Errorf("failed to get database handle: %w", err)
	}
	d, _ := conn.dialect()
	ph := conn.placeholderFunc()
	for _, instance := range instances {
		sql, args, _, err := BuildInsertSQLForPK(instance, m.tableName, m.primaryKeyColumn(), ph)
		if err != nil {
			return fmt.Errorf("failed to build insert SQL: %w", err)
		}
		id, err := ExecuteInsertTx(ctx, dbtx, d, sql, args)
		if err != nil {
			return err
		}
		if err := m.setID(instance, id); err != nil {
			return err
		}
	}
	return m.finalizeBulkInstances(ctx, instances)
}
