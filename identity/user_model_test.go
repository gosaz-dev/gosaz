package identity

import (
	"reflect"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/identity/models"
)

func resetUserModelForTest() {
	userModelMu.Lock()
	defer userModelMu.Unlock()
	userModel = nil
}

type customUser struct {
	models.User
	Phone string
}

type otherCustomUser struct {
	models.User
}

type ptrUser struct {
	*models.User
}

type genUser struct {
	models.User
	Phone string
}

type wrappedUser struct {
	genUser
}

type wrappedPtr struct {
	*genUser
}

func TestUserModelDefault(t *testing.T) {
	resetUserModelForTest()
	t.Cleanup(resetUserModelForTest)

	if got, want := UserModel(), reflect.TypeOf(models.User{}); got != want {
		t.Fatalf("UserModel() = %v, want %v", got, want)
	}
	if got := UserModelName(); got != DefaultUserModelName {
		t.Fatalf("UserModelName() = %q, want %q", got, DefaultUserModelName)
	}
	if err := CheckUserModel(""); err != nil {
		t.Fatalf("CheckUserModel(\"\") = %v, want nil", err)
	}
	if err := CheckUserModel("identity.User"); err != nil {
		t.Fatalf("CheckUserModel(\"identity.User\") = %v, want nil", err)
	}
	if err := CheckUserModel("  identity.User  "); err != nil {
		t.Fatalf("CheckUserModel(\"  identity.User  \") = %v, want nil", err)
	}

	err := CheckUserModel("auth.User")
	if err == nil {
		t.Fatal("CheckUserModel(\"auth.User\") = nil, want error")
	}
	if !strings.Contains(err.Error(), "UseUserModel") {
		t.Fatalf("CheckUserModel(\"auth.User\") error = %q, want mention of UseUserModel", err.Error())
	}
	wantErr := `auth.user_model is "auth.User" but main.go never calls identity.UseUserModel; add identity.UseUserModel[auth.User]()`
	if err.Error() != wantErr {
		t.Fatalf("CheckUserModel(\"auth.User\") error = %q, want %q", err.Error(), wantErr)
	}
}

func TestUseUserModelCustom(t *testing.T) {
	resetUserModelForTest()
	t.Cleanup(resetUserModelForTest)

	UseUserModel[customUser]()

	if got, want := UserModelName(), "identity.customUser"; got != want {
		t.Fatalf("UserModelName() = %q, want %q", got, want)
	}
	if got, want := UserModel(), reflect.TypeOf(customUser{}); got != want {
		t.Fatalf("UserModel() = %v, want %v", got, want)
	}
	if err := CheckUserModel("identity.customUser"); err != nil {
		t.Fatalf("CheckUserModel(\"identity.customUser\") = %v, want nil", err)
	}

	err := CheckUserModel("")
	if err == nil {
		t.Fatal("CheckUserModel(\"\") = nil, want error")
	}
	wantErr := `identity.UseUserModel registered identity.customUser but auth.user_model is "identity.User"; set auth.user_model: identity.customUser`
	if err.Error() != wantErr {
		t.Fatalf("CheckUserModel(\"\") error = %q, want %q", err.Error(), wantErr)
	}

	// Registering the same type again is a no-op.
	UseUserModel[customUser]()

	// Registering a different embedding type panics.
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic when registering a second user model, got nil")
		}
		wantPanic := "identity: UseUserModel: identity.customUser already registered, cannot register identity.otherCustomUser"
		if got, ok := r.(string); !ok || got != wantPanic {
			t.Fatalf("panic = %v, want %q", r, wantPanic)
		}
	}()
	UseUserModel[otherCustomUser]()
}

func TestUseUserModelPointerEmbedPanics(t *testing.T) {
	resetUserModelForTest()
	t.Cleanup(resetUserModelForTest)

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic when embedding *models.User, got nil")
		}
		wantPanic := "identity: UseUserModel: identity.ptrUser must embed identitymodels.User by value"
		if got, ok := r.(string); !ok || got != wantPanic {
			t.Fatalf("panic = %v, want %q", r, wantPanic)
		}
	}()
	UseUserModel[ptrUser]()
}

func TestUseUserModelIndirectEmbed(t *testing.T) {
	resetUserModelForTest()
	t.Cleanup(resetUserModelForTest)

	UseUserModel[wrappedUser]()

	if got, want := UserModelName(), "identity.wrappedUser"; got != want {
		t.Fatalf("UserModelName() = %q, want %q", got, want)
	}
	if got, want := UserModel(), reflect.TypeOf(wrappedUser{}); got != want {
		t.Fatalf("UserModel() = %v, want %v", got, want)
	}
	if err := CheckUserModel("identity.wrappedUser"); err != nil {
		t.Fatalf("CheckUserModel(\"identity.wrappedUser\") = %v, want nil", err)
	}
}

func TestUseUserModelIndirectPointerEmbedPanics(t *testing.T) {
	resetUserModelForTest()
	t.Cleanup(resetUserModelForTest)

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic when embedding *genUser, got nil")
		}
		wantPanic := "identity: UseUserModel: identity.wrappedPtr must embed identitymodels.User by value"
		if got, ok := r.(string); !ok || got != wantPanic {
			t.Fatalf("panic = %v, want %q", r, wantPanic)
		}
	}()
	UseUserModel[wrappedPtr]()
}

func TestCheckCustomUserModelName(t *testing.T) {
	// Non-clashing names must not panic.
	checkCustomUserModelName("auth.User")
	checkCustomUserModelName("identity.customUser")

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic when derived name equals DefaultUserModelName, got nil")
		}
		wantPanic := "identity: UseUserModel: identity.User has the same name as the built-in user model; rename the type or move it to another package"
		if got, ok := r.(string); !ok || got != wantPanic {
			t.Fatalf("panic = %v, want %q", r, wantPanic)
		}
	}()
	checkCustomUserModelName(DefaultUserModelName)
}

func TestCheckUserModelCustomMismatch(t *testing.T) {
	resetUserModelForTest()
	t.Cleanup(resetUserModelForTest)

	UseUserModel[customUser]()

	err := CheckUserModel("auth.User")
	if err == nil {
		t.Fatal("CheckUserModel(\"auth.User\") = nil, want error")
	}
	wantErr := `identity.UseUserModel registered identity.customUser but auth.user_model is "auth.User"; set auth.user_model: identity.customUser`
	if err.Error() != wantErr {
		t.Fatalf("CheckUserModel(\"auth.User\") error = %q, want %q", err.Error(), wantErr)
	}

	err = CheckUserModel("   ")
	if err == nil {
		t.Fatal("CheckUserModel(\"   \") = nil, want error")
	}
	wantEmptyErr := `identity.UseUserModel registered identity.customUser but auth.user_model is "identity.User"; set auth.user_model: identity.customUser`
	if err.Error() != wantEmptyErr {
		t.Fatalf("CheckUserModel(\"   \") error = %q, want %q", err.Error(), wantEmptyErr)
	}
}
