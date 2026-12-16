package lightup_test

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/hprasad98/lightup-go"
)

// Connect with a refresh token and a cluster ID, then list workspaces.
func ExampleNewClient() {
	c, err := lightup.NewClient(
		lightup.WithClusterID("trial"), // https://app.trial.lightup.ai
		lightup.WithRefreshToken(os.Getenv("LIGHTUP_REFRESH_TOKEN")),
	)
	if err != nil {
		log.Fatal(err)
	}

	workspaces, err := c.Workspace.ListWorkspaces(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, ws := range workspaces {
		fmt.Println(ws.Name, ws.UUID)
	}
}

// Use the credential file that lightctl writes to ~/.lightup/credential/.
// No options are needed when the file exists.
func ExampleNewClient_credentialFile() {
	c, err := lightup.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	health, err := c.Healthz.GetHealthzInfo(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(health)
}

// Connect to a server by URL and allow each HTTP attempt up to 10 seconds.
func ExampleWithTimeout() {
	c, err := lightup.NewClient(
		lightup.WithBaseURL("https://app.example.com"),
		lightup.WithRefreshToken(os.Getenv("LIGHTUP_REFRESH_TOKEN")),
		lightup.WithTimeout(10*time.Second),
	)
	if err != nil {
		log.Fatal(err)
	}
	_ = c
}
