package autocomplete

import (
	"context"
	"fmt"
	"sync"

	"github.com/urfave/cli/v3"

	"github.com/Scalingo/cli/config"
	"github.com/Scalingo/go-scalingo/v11"
	"github.com/Scalingo/go-scalingo/v11/debug"
	"github.com/Scalingo/go-utils/errors/v3"
)

func CollaboratorsAddAutoComplete(ctx context.Context, c *cli.Command) error {
	var err error
	appName := CurrentAppCompletion(ctx, c)
	if appName == "" {
		return nil
	}

	client, err := config.ScalingoClient(ctx)
	if err != nil {
		return errors.Wrapf(ctx, err, "fail to get Scalingo client")
	}

	// Only members of the organization can be added to an organization app, and the
	// API lists those who are not collaborators yet: suggest exactly them.
	currentApp, err := client.AppsShow(ctx, appName)
	if err == nil && currentApp.Project.OrganizationID != "" {
		candidates, err := client.CollaboratorCandidatesList(ctx, appName)
		if err != nil {
			return nil
		}
		for _, candidate := range candidates {
			fmt.Println(candidate.Email)
		}
		return nil
	}

	// On non-organization app, anyone can be invited by email: we suggest the collaborators
	// of the user's other apps who are not collaborators of this app yet.
	apps, err := appsList(ctx)
	if err != nil {
		debug.Println("fail to get apps list:", err)
		return nil
	}

	currentAppCollaborators, err := client.CollaboratorsList(ctx, appName)
	if err != nil {
		return nil
	}

	var apiError error
	ch := make(chan string)
	var wg sync.WaitGroup
	wg.Add(len(apps))
	for _, app := range apps {
		go func(app *scalingo.App) {
			defer wg.Done()
			appCollaborators, erro := client.CollaboratorsList(ctx, app.Name)
			if erro != nil {
				config.C.Logger.Println(erro.Error())
				apiError = erro
				return
			}
			for _, col := range appCollaborators {
				ch <- col.Email
			}
		}(app)
	}

	setEmails := make(map[string]bool)
	go func() {
		for content := range ch {
			setEmails[content] = true
		}
	}()
	wg.Wait()
	close(ch)

	if apiError != nil {
		return nil
	}

	for email := range setEmails {
		isAlreadyCollaborator := false
		for _, currentAppCol := range currentAppCollaborators {
			if currentAppCol.Email == email {
				isAlreadyCollaborator = true
			}
		}
		if !isAlreadyCollaborator {
			fmt.Println(email)
		}
	}
	return nil
}
