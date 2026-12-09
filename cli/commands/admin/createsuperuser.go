package admin

import (
	"bufio"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/identity"
	"github.com/gosaz-dev/gosaz/identity/service"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// CreateSuperUserCommand creates the createsuperuser command
type CreateSuperUserCommand struct{}

// NewCreateSuperUserCommand creates a new instance of CreateSuperUserCommand
func NewCreateSuperUserCommand() *CreateSuperUserCommand {
	return &CreateSuperUserCommand{}
}

// Definition returns the cobra command definition
func (c *CreateSuperUserCommand) Definition() *cobra.Command {
	return &cobra.Command{
		Use:   "createsuperuser",
		Short: "Create admin superuser",
		Long:  "Create a superuser account for the admin interface",
	}
}

// Execute runs the command logic
func (c *CreateSuperUserCommand) Execute(ctx *core.Context, args []string) error {
	// Connect to database
	database, err := db.NewDBFromConfig(ctx.Config)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer database.Close()

	// Fail fast, before prompting, when the users table created by the auth
	// app's migrations is missing from the database.
	if err := checkUsersTableExists(database); err != nil {
		return err
	}

	// Prompt for user details
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Username: ")
	username, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("failed to read username: %w", err)
	}
	username = strings.TrimSpace(username)
	if username == "" {
		return fmt.Errorf("username cannot be empty")
	}

	fmt.Print("Email: ")
	email, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("failed to read email: %w", err)
	}
	email = strings.TrimSpace(email)
	if email == "" {
		return fmt.Errorf("email cannot be empty")
	}

	// Read password (without echo)
	fmt.Print("Password: ")
	password, err := readPassword(reader)
	if err != nil {
		return fmt.Errorf("failed to read password: %w", err)
	}
	if password == "" {
		return fmt.Errorf("password cannot be empty")
	}

	fmt.Print("\nPassword (again): ")
	passwordConfirm, err := readPassword(reader)
	if err != nil {
		return fmt.Errorf("failed to read password confirmation: %w", err)
	}
	if password != passwordConfirm {
		return fmt.Errorf("passwords do not match")
	}

	// Create superuser using new user system
	cmdCtx := context.Background()
	userSystem, err := identity.SetupIdentitySystem(database, nil)
	if err != nil {
		return fmt.Errorf("failed to setup user system: %w", err)
	}

	// Create superuser request
	createReq := &service.CreateUserRequest{
		Username: username,
		Email:    email,
		Password: password,
		IsStaff:  true,
		IsActive: true,
	}

	// Create user first
	user, err := userSystem.UserService.CreateUser(cmdCtx, createReq)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	// Update to superuser
	isSuperuser := true
	updateReq := &service.UpdateUserRequest{
		IsSuperuser: &isSuperuser,
	}
	user, err = userSystem.UserService.UpdateUser(cmdCtx, user.ID, updateReq)
	if err != nil {
		return fmt.Errorf("failed to set superuser flag: %w", err)
	}

	fmt.Printf("\n✓ Superuser created successfully (ID: %d, Username: %s)\n", user.ID, user.Username)
	return nil
}

// errNoUsersTable is returned when the users table owned by the identity
// system is missing from the database.
var errNoUsersTable = errors.New(`users table not found: run "saz auth", then "saz makemigrations auth --auto --models ./app" and "saz migrate up" before creating a superuser`)

// checkUsersTableExists reports whether the users table is present in the
// database, querying the driver's catalog: information_schema on PostgreSQL,
// sqlite_master on SQLite.
func checkUsersTableExists(database *db.DB) error {
	var query string
	switch database.Driver {
	case "postgres", "postgresql":
		query = `SELECT 1 WHERE to_regclass('users') IS NOT NULL`
	default: // sqlite3
		query = `SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = 'users' LIMIT 1`
	}

	var found int
	err := database.QueryRow(query).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return errNoUsersTable
	}
	if err != nil {
		return fmt.Errorf("failed to check if users table exists: %w", err)
	}
	return nil
}

// readPassword reads a password without echoing if stdin is a terminal,
// or reads a line from reader if stdin is not a terminal.
func readPassword(reader *bufio.Reader) (string, error) {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		bytePassword, err := term.ReadPassword(int(os.Stdin.Fd()))
		if err != nil {
			return "", fmt.Errorf("failed to read password: %w", err)
		}
		fmt.Println()
		return strings.TrimSpace(string(bytePassword)), nil
	}

	if reader == nil {
		reader = bufio.NewReader(os.Stdin)
	}
	password, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("failed to read password: %w", err)
	}
	return strings.TrimSpace(password), nil
}
