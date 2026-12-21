package generator

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/constant"
	"go/printer"
	"go/token"
	"math"
	"strconv"
	"strings"

	"github.com/gosaz-dev/gosaz/schema"
)

// extractFields extracts field definitions from Fields() method
func (p *ASTParser) extractFields(method *ast.FuncDecl) ([]FieldDefinition, error) {
	var fields []FieldDefinition
	processed := make(map[*ast.CallExpr]bool)
	var calls []*ast.CallExpr

	if method == nil || method.Body == nil {
		return fields, nil
	}

	assignedExprs := collectAssignedExprs(method.Body)

	collectCalls := func(exprs []ast.Expr) {
		for _, expr := range exprs {
			expr = p.resolveAssignedExpr(expr, assignedExprs)
			if call, ok := expr.(*ast.CallExpr); ok && !processed[call] {
				processed[call] = true
				calls = append(calls, call)
			}
		}
	}

	// Walk the method body to find field definitions
	for _, stmt := range method.Body.List {
		switch s := stmt.(type) {
		case *ast.ReturnStmt:
			for _, result := range s.Results {
				resExpr := p.resolveAssignedExpr(result, assignedExprs)
				if compLit, ok := resExpr.(*ast.CompositeLit); ok {
					collectCalls(compLit.Elts)
				}
			}
		case *ast.DeclStmt:
			if gen, ok := s.Decl.(*ast.GenDecl); ok && gen.Tok == token.VAR {
				for _, spec := range gen.Specs {
					if valSpec, ok := spec.(*ast.ValueSpec); ok {
						for _, val := range valSpec.Values {
							if compLit, ok := val.(*ast.CompositeLit); ok {
								collectCalls(compLit.Elts)
							}
						}
					}
				}
			}
		case *ast.ExprStmt:
			if call, ok := s.X.(*ast.CallExpr); ok && isAppend(call) {
				collectCalls(call.Args[1:])
			}
		case *ast.AssignStmt:
			for _, rhs := range s.Rhs {
				switch rhs := rhs.(type) {
				case *ast.CompositeLit:
					collectCalls(rhs.Elts)
				case *ast.CallExpr:
					if isAppend(rhs) {
						collectCalls(rhs.Args[1:])
					}
				}
			}
		}
	}

	for _, call := range calls {
		field, err := p.extractFieldFromCall(call)
		if err != nil {
			return nil, err
		}
		if field != nil {
			fields = append(fields, *field)
		}
	}

	return fields, nil
}

// extractFieldFromCall extracts a field definition from a call expression (which may be a method chain)
func (p *ASTParser) extractFieldFromCall(call *ast.CallExpr) (*FieldDefinition, error) {
	// Find the field builder call in the chain (Int64, String, etc.)
	fieldBuilderCall, fieldType, fieldName := p.findFieldBuilderInChain(call)
	if fieldBuilderCall == nil || fieldName == "" {
		return nil, nil
	}

	options := make(map[string]interface{})
	if err := p.extractOptionsFromVariadicArgs(fieldBuilderCall, options); err != nil {
		return nil, err
	}
	if err := p.extractOptionsFromChain(call, options); err != nil {
		return nil, err
	}

	// Build validation tag
	validationTag := p.buildValidationTag(fieldType, options)

	// Extract field properties from options
	required, explicitRequiredness := options["required"].(bool)

	primaryKey := false
	if pk, ok := options["primary"].(bool); ok {
		primaryKey = pk
	} else if pk, ok := options["primary_key"].(bool); ok {
		primaryKey = pk
	}
	if primaryKey {
		required = true
	}

	autoIncrement := false
	if ai, ok := options["auto_increment"].(bool); ok {
		autoIncrement = ai
	}

	defaultValue := options["default"]

	goType := p.mapFieldTypeToGoType(fieldType)
	if goType == "time.Time" && explicitRequiredness && !required {
		goType = "*time.Time"
	}
	if fieldType == typedFieldType {
		validationTag = ""
		if bareType, imports, ok := p.resolveTypedFieldType(fieldBuilderCall); ok {
			options[optionGoType] = bareType
			if len(imports) > 0 {
				options[optionGoImports] = imports
			}
			goType = bareType
			// A nullable column needs a pointer so NULL is distinct from the
			// zero value; requiredness is final after every option applied.
			if !required {
				goType = "*" + goType
			}
		}
	}

	return &FieldDefinition{
		Name:          fieldName,
		Type:          fieldType,
		GoType:        goType,
		ValidationTag: validationTag,
		Required:      required,
		PrimaryKey:    primaryKey,
		AutoIncrement: autoIncrement,
		Default:       defaultValue,
		Options:       options,
	}, nil
}

// findFieldBuilderInChain finds the field builder call in a method chain and returns it along with field type and name
func (p *ASTParser) findFieldBuilderInChain(expr ast.Expr) (*ast.CallExpr, string, string) {
	switch x := expr.(type) {
	case *ast.CallExpr:
		if fieldType, ok := p.indexedFieldBuilderName(x.Fun); ok {
			if p.isFieldBuilder(fieldType) {
				fieldName := p.extractStringArg(x)
				return x, fieldType, fieldName
			}
		}
		if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
			// Check if this is a field builder call
			fieldType := sel.Sel.Name
			if p.isFieldBuilder(fieldType) {
				fieldName := p.extractStringArg(x)
				return x, fieldType, fieldName
			}

			// Otherwise, continue traversing down the chain
			return p.findFieldBuilderInChain(sel.X)
		}
		// Not a selector, might be the function itself
		return p.findFieldBuilderInChain(x.Fun)
	case *ast.SelectorExpr:
		// Continue traversing
		return p.findFieldBuilderInChain(x.X)
	}
	return nil, "", ""
}

func indexedFieldBuilderName(expr ast.Expr) (string, bool) {
	var base ast.Expr
	switch indexed := expr.(type) {
	case *ast.IndexExpr:
		base = indexed.X
	case *ast.IndexListExpr:
		base = indexed.X
	default:
		return "", false
	}
	selector, ok := base.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	return selector.Sel.Name, true
}

func (p *ASTParser) indexedFieldBuilderName(expr ast.Expr) (string, bool) {
	name, ok := indexedFieldBuilderName(expr)
	if !ok {
		return "", false
	}
	var base ast.Expr
	switch indexed := expr.(type) {
	case *ast.IndexExpr:
		base = indexed.X
	case *ast.IndexListExpr:
		base = indexed.X
	}
	selector, ok := base.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	qualifier, ok := selector.X.(*ast.Ident)
	return name, ok && p.schemaAliases[qualifier.Name]
}

func (p *ASTParser) expressionString(expr ast.Expr) string {
	if expr == nil {
		return "expression"
	}
	var output bytes.Buffer
	if err := printer.Fprint(&output, p.fset, expr); err != nil {
		return "expression"
	}
	return output.String()
}

// extractOptionsFromChain extracts all options from a method chain
func (p *ASTParser) extractOptionsFromChain(expr ast.Expr, options map[string]interface{}) error {
	switch x := expr.(type) {
	case *ast.CallExpr:
		if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
			if err := p.extractOptionsFromChain(sel.X, options); err != nil {
				return err
			}
			if name := sel.Sel.Name; name != "Build" && !p.isFieldBuilder(name) {
				return p.extractOptionFromMethod(name, x, options)
			}
			return nil
		}
		return p.extractOptionsFromChain(x.Fun, options)
	case *ast.SelectorExpr:
		return p.extractOptionsFromChain(x.X, options)
	}
	return nil
}

// extractOptionsFromVariadicArgs extracts options from variadic arguments of
// functional-style field builder calls like:
//
//	schema.StringField("name", schema.Required(), schema.MaxLength(200))
//
// The variadic args are call expressions passed as arguments at index 1+.
func (p *ASTParser) extractOptionsFromVariadicArgs(fieldBuilderCall *ast.CallExpr, options map[string]interface{}) error {
	start := 1
	if fieldType, ok := p.indexedFieldBuilderName(fieldBuilderCall.Fun); ok && fieldType == typedFieldType {
		start = 2
		options[optionCustom] = true
		if len(fieldBuilderCall.Args) > 1 {
			if sqlType, ok := literalString(fieldBuilderCall.Args[1]); ok && strings.TrimSpace(sqlType) != "" {
				options[optionDBType] = strings.TrimSpace(sqlType)
			}
		}
	}
	// Skip constructor arguments; process the remaining variadic option args.
	for i := start; i < len(fieldBuilderCall.Args); i++ {
		arg := fieldBuilderCall.Args[i]
		optionCall, ok := arg.(*ast.CallExpr)
		if !ok {
			continue
		}
		// The option call is something like schema.Required() or schema.MaxLength(200)
		var methodName string
		switch fn := optionCall.Fun.(type) {
		case *ast.SelectorExpr:
			methodName = fn.Sel.Name
		case *ast.Ident:
			methodName = fn.Name
		default:
			continue
		}
		if err := p.extractOptionFromMethod(methodName, optionCall, options); err != nil {
			return err
		}
	}
	return nil
}

// isFieldBuilder checks if a name is a field builder function
func (p *ASTParser) isFieldBuilder(name string) bool {
	builders := []string{
		"Int64", "Int32", "Int",
		"String", "Text",
		"Bool",
		"Time", "Date", "DateTime",
		"Email", "URL", "UUID",
		"JSON", "Bytes",
		"Float64", "Decimal",
		"ForeignKey", "OneToOne", "OneToMany", "ManyToMany",
		// Functional variants
		"Int64Field", "Int32Field", "IntField",
		"StringField", "TextField",
		"BoolField",
		"TimeField", "DateField", "DateTimeField",
		"EmailField", "URLField", "UUIDField",
		"JSONField", "BytesField",
		"Float64Field", "DecimalField",
		"Float32Field", "FloatField",
		"ForeignKeyField", "OneToOneField", "OneToManyField", "ManyToManyField",
		"TypedField",
	}
	for _, b := range builders {
		if name == b {
			return true
		}
	}
	return false
}

// NormalizeFieldType returns the canonical bare field type name for a recorded
// schema field builder name (for example, "EmailField" -> "Email",
// "IntField" -> "Int", "FloatField" -> "Float64", "Float32Field" -> "Float32").
// Unknown names are returned unchanged.
func NormalizeFieldType(fieldType string) string {
	base := strings.TrimSuffix(fieldType, "Field")
	switch base {
	case "Int64", "Int32", "Int",
		"String", "Text",
		"Bool",
		"Time", "Date", "DateTime",
		"Email", "URL", "UUID",
		"JSON", "Bytes",
		"Float64", "Float32", "Decimal",
		"ForeignKey", "OneToOne", "OneToMany", "ManyToMany":
		return base
	case "Float":
		return "Float64"
	default:
		return fieldType
	}
}

// mapFieldTypeToGoType maps field builder type to Go type
func (p *ASTParser) mapFieldTypeToGoType(fieldType string) string {
	mapping := map[string]string{
		"Int64":      "int64",
		"Int32":      "int32",
		"Int":        "int64", // Alias for Int64
		"String":     "string",
		"Text":       "string",
		"Bool":       "bool",
		"Time":       "time.Time",
		"Date":       "time.Time",
		"DateTime":   "time.Time",
		"Email":      "string",
		"URL":        "string",
		"UUID":       "string",
		"JSON":       "schema.JSON",
		"Bytes":      "[]byte",
		"Float64":    "float64",
		"Float32":    "float32",
		"Decimal":    "float64",
		"ForeignKey": "int64", // Foreign keys are typically int64
		"OneToOne":   "int64",
		"OneToMany":  "int64",
		"ManyToMany": "int64",
	}

	if goType, ok := mapping[NormalizeFieldType(fieldType)]; ok {
		return goType
	}

	return "interface{}"
}

var fieldOptionParsers = map[string]func(p *ASTParser, call *ast.CallExpr, options map[string]interface{}){
	"Primary":              parsePrimaryOption,
	"AutoIncrement":        trueOption("auto_increment"),
	"Required":             trueOption("required"),
	"Optional":             parseOptionalOption,
	"Unique":               trueOption("unique"),
	"Blank":                trueOption("blank"),
	"DBIndex":              trueOption("db_index"),
	"DBColumn":             stringOption("db_column"),
	"MaxLength":            intOption("max_length"),
	"MinLength":            intOption("min_length"),
	"MaxValue":             floatOption("max_value"),
	"MinValue":             floatOption("min_value"),
	"HelpText":             stringOption("help_text"),
	"VerboseName":          stringOption("verbose_name"),
	"AutoNow":              trueOption("auto_now"),
	"AutoNowAdd":           trueOption("auto_now_add"),
	"WriteOnly":            trueOption("write_only"),
	"Serialize":            boolOption("serialize"),
	"Editable":             boolOption("editable"),
	"OperationOnly":        trueOption("operation_only"),
	"UniqueForDate":        stringOption("unique_for_date"),
	"UniqueForMonth":       stringOption("unique_for_month"),
	"UniqueForYear":        stringOption("unique_for_year"),
	"ValidationTag":        stringOption("validation_tag"),
	"ErrorMessages":        parseErrorMessagesOption,
	"Choices":              parseChoicesOption,
	"ChoicesOpts":          parseChoicesOptsOption,
	"ChoicesFromPairsOpts": parseChoicePairsOption,
	"MaxDigits":            intOption("max_digits"),
	"DecimalPlaces":        intOption("decimal_places"),
	"DBDefault":            stringOption("db_default"),
	"GeneratedColumn":      parseGeneratedColumnOption,
	"DBComment":            stringOption("db_comment"),
	"DBCollation":          stringOption("db_collation"),
	"DBTablespace":         stringOption("db_tablespace"),
	"DBType":               stringOption(optionDBType),
	"SQLiteType":           stringOption(optionSQLiteType),
}

// unsupportedStaticFieldOptions lists exported schema.FieldOpt constructors
// that accept runtime Go values and cannot be evaluated during static AST
// parsing, mapped to the precise diagnostic message reported when used.
var unsupportedStaticFieldOptions = map[string]string{
	"Validators": "schema.Validators(...) accepts runtime Validator values and cannot be evaluated during static generation",
}

func trueOption(key string) func(*ASTParser, *ast.CallExpr, map[string]interface{}) {
	return func(_ *ASTParser, _ *ast.CallExpr, options map[string]interface{}) {
		options[key] = true
	}
}

func stringOption(key string) func(*ASTParser, *ast.CallExpr, map[string]interface{}) {
	return func(p *ASTParser, call *ast.CallExpr, options map[string]interface{}) {
		if len(call.Args) > 0 {
			if val := p.extractStringArg(call); val != "" {
				options[key] = val
			}
		}
	}
}

func intOption(key string) func(*ASTParser, *ast.CallExpr, map[string]interface{}) {
	return func(p *ASTParser, call *ast.CallExpr, options map[string]interface{}) {
		if len(call.Args) > 0 {
			if val := p.extractIntArg(call); val != nil {
				options[key] = *val
			}
		}
	}
}

func floatOption(key string) func(*ASTParser, *ast.CallExpr, map[string]interface{}) {
	return func(p *ASTParser, call *ast.CallExpr, options map[string]interface{}) {
		if len(call.Args) > 0 {
			if val := p.extractFloatArg(call); val != nil {
				options[key] = *val
			}
		}
	}
}

func boolOption(key string) func(*ASTParser, *ast.CallExpr, map[string]interface{}) {
	return func(p *ASTParser, call *ast.CallExpr, options map[string]interface{}) {
		if len(call.Args) > 0 {
			if val := p.extractBoolArg(call); val != nil {
				options[key] = *val
			}
		}
	}
}

func parsePrimaryOption(_ *ASTParser, _ *ast.CallExpr, options map[string]interface{}) {
	options["primary"] = true
	options["primary_key"] = true
}

func parseOptionalOption(_ *ASTParser, _ *ast.CallExpr, options map[string]interface{}) {
	options["required"] = false
}

func parseChoicesOption(p *ASTParser, call *ast.CallExpr, options map[string]interface{}) {
	if len(call.Args) == 0 {
		return
	}
	options["has_choices"] = true
	var choices []string
	for _, arg := range call.Args {
		if comp, ok := arg.(*ast.CompositeLit); ok {
			for _, elt := range comp.Elts {
				if value, ok := p.stringConstant(elt); ok {
					choices = append(choices, value)
				}
			}
		} else if value, ok := p.stringConstant(arg); ok {
			choices = append(choices, value)
		}
	}
	if len(choices) > 0 {
		options["choices"] = choices
	}
}

func parseChoicePairsOption(p *ASTParser, call *ast.CallExpr, options map[string]interface{}) {
	pairs := make([]string, 0, len(call.Args))
	for _, arg := range call.Args {
		value, ok := p.stringConstant(arg)
		if !ok {
			return
		}
		pairs = append(pairs, value)
	}
	choices := make([]string, 0, len(pairs))
	if len(pairs)%2 == 0 {
		for i := 0; i < len(pairs); i += 2 {
			choices = append(choices, pairs[i])
		}
	} else {
		choices = pairs
	}
	options["has_choices"] = true
	options["choices"] = choices
}

func (p *ASTParser) isSchemaSym(expr ast.Expr, name string) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && p.isSchemaQualifier(pkg.Name)
}

func (p *ASTParser) extractNewChoiceCall(call *ast.CallExpr) (string, bool) {
	if !p.isSchemaSym(call.Fun, "NewChoice") || len(call.Args) != 2 {
		return "", false
	}
	val, ok1 := p.stringConstant(call.Args[0])
	_, ok2 := p.stringConstant(call.Args[1])
	return val, ok1 && ok2
}

func (p *ASTParser) extractChoiceCompositeLit(comp *ast.CompositeLit) (string, bool) {
	if !p.isSchemaSym(comp.Type, "Choice") || len(comp.Elts) == 0 || len(comp.Elts) > 2 {
		return "", false
	}
	if _, isKeyed := comp.Elts[0].(*ast.KeyValueExpr); isKeyed {
		var val string
		var hasVal bool
		for _, elt := range comp.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				return "", false
			}
			key, ok := kv.Key.(*ast.Ident)
			if !ok {
				return "", false
			}
			unquoted, ok := p.stringConstant(kv.Value)
			if !ok {
				return "", false
			}
			switch key.Name {
			case "Value":
				val = unquoted
				hasVal = true
			case "Label":
			default:
				return "", false
			}
		}
		return val, hasVal
	}
	val, ok := p.stringConstant(comp.Elts[0])
	if !ok {
		return "", false
	}
	if len(comp.Elts) == 2 {
		if _, ok := p.stringConstant(comp.Elts[1]); !ok {
			return "", false
		}
	}
	return val, true
}

func (p *ASTParser) extractChoiceExprValue(expr ast.Expr) (string, bool) {
	switch node := expr.(type) {
	case *ast.CallExpr:
		return p.extractNewChoiceCall(node)
	case *ast.CompositeLit:
		return p.extractChoiceCompositeLit(node)
	default:
		return "", false
	}
}

func parseChoicesOptsOption(p *ASTParser, call *ast.CallExpr, options map[string]interface{}) {
	if len(call.Args) == 0 {
		return
	}
	choices := make([]string, 0, len(call.Args))
	for _, arg := range call.Args {
		val, ok := p.extractChoiceExprValue(arg)
		if !ok {
			return
		}
		choices = append(choices, val)
	}
	options["has_choices"] = true
	options["choices"] = choices
}

func parseGeneratedColumnOption(p *ASTParser, call *ast.CallExpr, options map[string]interface{}) {
	options["generated"] = true
	if len(call.Args) > 0 {
		if expr := p.extractStringArg(call); expr != "" {
			options["generated_expr"] = expr
		}
	}
	if len(call.Args) > 1 {
		if stored := p.extractBoolArgAt(call, 1); stored != nil {
			options["generated_stored"] = *stored
		}
	}
}

func (p *ASTParser) extractStringMapLit(comp *ast.CompositeLit) (map[string]string, bool) {
	if comp == nil {
		return nil, false
	}
	msgs := make(map[string]string, len(comp.Elts))
	for _, elt := range comp.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return nil, false
		}
		key, ok := p.stringConstant(kv.Key)
		if !ok {
			return nil, false
		}
		val, ok := p.stringConstant(kv.Value)
		if !ok {
			return nil, false
		}
		msgs[key] = val
	}
	return msgs, true
}

func parseErrorMessagesOption(p *ASTParser, call *ast.CallExpr, options map[string]interface{}) {
	if len(call.Args) != 1 {
		return
	}
	comp, ok := call.Args[0].(*ast.CompositeLit)
	if !ok {
		return
	}
	if msgs, ok := p.extractStringMapLit(comp); ok {
		options["error_messages"] = msgs
	}
}

func isStaticFieldOption(name string) bool {
	_, ok := fieldOptionParsers[name]
	return ok || name == "Default"
}

func (p *ASTParser) extractOptionFromMethod(methodName string, call *ast.CallExpr, options map[string]interface{}) error {
	if methodName == "Default" {
		if len(call.Args) != 1 {
			return fmt.Errorf("%s: Default expects one argument", p.fset.Position(call.Pos()))
		}
		arg := call.Args[0]
		value, ok := p.defaultConstant(arg)
		if !ok {
			return fmt.Errorf("%s: Default(%s) requires a static string, boolean, real number, or nil", p.fset.Position(arg.Pos()), p.expressionString(arg))
		}
		options["default"] = value
	} else if parse, ok := fieldOptionParsers[methodName]; ok {
		parse(p, call, options)
	}
	return nil
}

func (p *ASTParser) defaultConstant(expr ast.Expr) (any, bool) {
	if p.values[expr].IsNil() {
		return nil, true
	}
	value := p.constantValue(expr)
	switch value.Kind() {
	case constant.String:
		return constant.StringVal(value), true
	case constant.Bool:
		return constant.BoolVal(value), true
	case constant.Int:
		if n, ok := constant.Int64Val(value); ok {
			// Small defaults retain their int type, with the same range on every GOARCH.
			if n >= math.MinInt32 && n <= math.MaxInt32 {
				return int(n), true
			}
			return n, true
		}
		n, ok := constant.Uint64Val(value)
		return n, ok
	case constant.Float:
		n, _ := constant.Float64Val(value)
		return n, !math.IsInf(n, 0)
	}
	if str, ok := p.schemaConstantString(expr); ok {
		return str, true
	}
	return nil, false
}

// buildValidationTag builds a validation tag from field type and options
func (p *ASTParser) buildValidationTag(fieldType string, options map[string]interface{}) string {
	var tags []string

	normalizedType := NormalizeFieldType(fieldType)
	if normalizedType == "TypedField" {
		return ""
	}
	if customTag, ok := options["validation_tag"].(string); ok && customTag != "" {
		return customTag
	}
	required, _ := options["required"].(bool)
	blank, _ := options["blank"].(bool)
	isFormatField := normalizedType == "Email" || normalizedType == "URL" || normalizedType == "UUID"

	// A field whose Default names a database function is filled by the
	// database when left empty, so the empty value is valid on insert.
	// Format validators (email/url/uuid) reject "" in go-playground/validator
	// unless omitempty precedes them on optional or Blank() string fields.
	if schema.IsDatabaseFunctionDefault(options["default"]) || (isFormatField && (!required || blank)) {
		tags = append(tags, "omitempty")
	} else if required {
		// Numeric zero and false are valid scalar values. HTTP input
		// presence is checked before model validation; go-playground's
		// required rule would conflate these values with missing input.
		goType := p.mapFieldTypeToGoType(fieldType)
		if goType != "bool" && !strings.HasPrefix(goType, "int") && !strings.HasPrefix(goType, "float") {
			tags = append(tags, "required")
		}
	}

	// Unique
	if unique, ok := options["unique"].(bool); ok && unique {
		tags = append(tags, "unique")
	}

	// Choices
	if choices, ok := options["choices"].([]string); ok && len(choices) > 0 {
		tags = append(tags, "oneof="+strings.Join(choices, " "))
	}

	// Type-specific validations
	switch normalizedType {
	case "Email":
		tags = append(tags, "email")
	case "URL":
		tags = append(tags, "url")
	case "UUID":
		tags = append(tags, "uuid")
	}

	// MaxLength
	if maxLen, ok := options["max_length"]; ok {
		if maxLenInt, ok := maxLen.(int); ok && maxLenInt > 0 {
			tags = append(tags, fmt.Sprintf("max=%d", maxLenInt))
		}
	}

	// MinLength
	if minLen, ok := options["min_length"]; ok {
		if minLenInt, ok := minLen.(int); ok && minLenInt > 0 {
			tags = append(tags, fmt.Sprintf("min=%d", minLenInt))
		}
	}

	// MaxValue (numeric)
	if maxVal, ok := options["max_value"]; ok {
		switch v := maxVal.(type) {
		case float64:
			tags = append(tags, "lte="+strconv.FormatFloat(v, 'f', -1, 64))
		case int:
			tags = append(tags, fmt.Sprintf("lte=%d", v))
		}
	}

	// MinValue (numeric)
	if minVal, ok := options["min_value"]; ok {
		switch v := minVal.(type) {
		case float64:
			tags = append(tags, "gte="+strconv.FormatFloat(v, 'f', -1, 64))
		case int:
			tags = append(tags, fmt.Sprintf("gte=%d", v))
		}
	}

	// MaxDigits (decimal)
	if maxDigits, ok := options["max_digits"]; ok {
		if maxDigitsInt, ok := maxDigits.(int); ok && maxDigitsInt > 0 {
			tags = append(tags, fmt.Sprintf("decimal_max_digits=%d", maxDigitsInt))
		}
	}

	// DecimalPlaces
	if decPlaces, ok := options["decimal_places"]; ok {
		if decPlacesInt, ok := decPlaces.(int); ok && decPlacesInt >= 0 {
			tags = append(tags, fmt.Sprintf("decimal_places=%d", decPlacesInt))
		}
	}

	if len(tags) == 0 {
		return ""
	}

	return strings.Join(tags, ",")
}
