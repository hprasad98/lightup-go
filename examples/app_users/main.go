// Command app_users looks up an app user by email and fetches the same user
// by numeric ID, then prints the numeric ID and role. It reads
// LIGHTUP_USER_EMAIL from the environment. It is read-only and does not change
// anything.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/hprasad98/lightup-go"
)

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	email := strings.TrimSpace(os.Getenv("LIGHTUP_USER_EMAIL"))
	if email == "" {
		return fmt.Errorf("environment variable LIGHTUP_USER_EMAIL is required")
	}

	c, err := lightup.NewClient()
	if err != nil {
		return fmt.Errorf("create client: %w", err)
	}

	user, err := c.User.GetAppUser(ctx, email)
	if err != nil {
		return fmt.Errorf("get app user: %w", err)
	}
	if user.ID == 0 {
		return fmt.Errorf("app user has no numeric id")
	}

	userID := strconv.FormatInt(user.ID, 10)
	fetched, err := c.User.GetAppUserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("get app user by id %s: %w", userID, err)
	}

	fmt.Printf("id=%d role=%s\n", fetched.ID, fetched.Role)

	// To update the user's app role (not executed here):
	// _, err = c.User.UpdateAppUserRole(ctx, userID, client.AppRoleEditor)

	return nil
}
