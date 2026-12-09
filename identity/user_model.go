package identity

import (
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/gosaz-dev/gosaz/identity/models"
)

// DefaultUserModelName names the built-in user model in the auth.user_model setting.
const DefaultUserModelName = "identity.User"

var (
	baseUserType = reflect.TypeOf(models.User{})

	userModelMu sync.Mutex
	userModel   reflect.Type
)

// UseUserModel registers a custom user model that embeds models.User by value.
// Registering the same type more than once is a no-op; registering a different
// type panics.
func UseUserModel[T any, PT interface {
	*T
	models.BaseUser
}]() {
	t := reflect.TypeFor[T]()
	name := userModelName(t)
	if !embedsBaseUserByValue(t) {
		panic(fmt.Sprintf("identity: UseUserModel: %s must embed identitymodels.User by value", name))
	}
	checkCustomUserModelName(name)

	userModelMu.Lock()
	defer userModelMu.Unlock()

	if userModel == t {
		return
	}
	if userModel != nil {
		panic(fmt.Sprintf("identity: UseUserModel: %s already registered, cannot register %s", userModelName(userModel), name))
	}
	userModel = t
}

func checkCustomUserModelName(name string) {
	if name == DefaultUserModelName {
		panic(fmt.Sprintf("identity: UseUserModel: %s has the same name as the built-in user model; rename the type or move it to another package", name))
	}
}

// UserModel returns the registered custom user struct type, or models.User when
// none is registered.
func UserModel() reflect.Type {
	userModelMu.Lock()
	defer userModelMu.Unlock()

	if userModel == nil {
		return baseUserType
	}
	return userModel
}

// UserModelName returns "<last package path segment>.<TypeName>" for the
// registered custom user model, or DefaultUserModelName when none is registered.
func UserModelName() string {
	userModelMu.Lock()
	defer userModelMu.Unlock()

	if userModel == nil {
		return DefaultUserModelName
	}
	return userModelName(userModel)
}

// CheckUserModel verifies that the auth.user_model setting matches the
// registered user model.
func CheckUserModel(setting string) error {
	want := strings.TrimSpace(setting)

	userModelMu.Lock()
	custom := userModel
	userModelMu.Unlock()

	if custom == nil {
		if want == "" || want == DefaultUserModelName {
			return nil
		}
		return fmt.Errorf("auth.user_model is %q but main.go never calls identity.UseUserModel; add identity.UseUserModel[%s]()", want, want)
	}

	registered := userModelName(custom)
	if want == "" {
		return fmt.Errorf("identity.UseUserModel registered %s but auth.user_model is %q; set auth.user_model: %s", registered, DefaultUserModelName, registered)
	}
	if want == registered {
		return nil
	}
	return fmt.Errorf("identity.UseUserModel registered %s but auth.user_model is %q; set auth.user_model: %s", registered, want, registered)
}

const maxUserModelEmbedDepth = 8

func embedsBaseUserByValue(t reflect.Type) bool {
	return embedsBaseUserByValueDepth(t, 0)
}

func embedsBaseUserByValueDepth(t reflect.Type, depth int) bool {
	if t == nil || t.Kind() != reflect.Struct || depth >= maxUserModelEmbedDepth {
		return false
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.Anonymous {
			continue
		}
		if f.Type == baseUserType {
			return true
		}
		if f.Type.Kind() == reflect.Struct && embedsBaseUserByValueDepth(f.Type, depth+1) {
			return true
		}
	}
	return false
}

func userModelName(t reflect.Type) string {
	if t == nil {
		return DefaultUserModelName
	}
	pkg := t.PkgPath()
	name := t.Name()
	if pkg == "" || name == "" {
		return t.String()
	}
	if idx := strings.LastIndex(pkg, "/"); idx >= 0 {
		pkg = pkg[idx+1:]
	}
	return pkg + "." + name
}
