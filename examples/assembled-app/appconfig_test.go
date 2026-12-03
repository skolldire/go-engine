package main

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/appconfig"
	"github.com/aws/aws-sdk-go-v2/service/appconfig/types"
	"github.com/skolldire/go-engine/aws/core"
)

type appConfigFixture struct {
	client                                      *appconfig.Client
	versions                                    []int32
	application, environment, profile, strategy *string
}

func provisionAppConfig(t *testing.T, ctx context.Context, session *core.Session, name string) *appConfigFixture {
	t.Helper()
	client := appconfig.NewFromConfig(session.Raw())
	app, err := client.CreateApplication(ctx, &appconfig.CreateApplicationInput{Name: aws.String(name)})
	if err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := client.DeleteApplication(ctx, &appconfig.DeleteApplicationInput{ApplicationId: app.Id})
		return err
	})
	profile, err := client.CreateConfigurationProfile(ctx, &appconfig.CreateConfigurationProfileInput{
		ApplicationId: app.Id, Name: aws.String("approval-policy"), LocationUri: aws.String("hosted"),
	})
	if err != nil {
		t.Fatal(err)
	}
	fixture := &appConfigFixture{client: client, application: app.Id, profile: profile.Id}
	deliveryCleanup(t, func(ctx context.Context) error {
		var cleanupErr error
		for _, version := range fixture.versions {
			_, err := client.DeleteHostedConfigurationVersion(ctx, &appconfig.DeleteHostedConfigurationVersionInput{
				ApplicationId: app.Id, ConfigurationProfileId: profile.Id, VersionNumber: aws.Int32(version),
			})
			cleanupErr = errors.Join(cleanupErr, err)
		}
		_, err := client.DeleteConfigurationProfile(ctx, &appconfig.DeleteConfigurationProfileInput{ApplicationId: app.Id, ConfigurationProfileId: profile.Id})
		return errors.Join(cleanupErr, err)
	})
	env, err := client.CreateEnvironment(ctx, &appconfig.CreateEnvironmentInput{ApplicationId: app.Id, Name: aws.String("local")})
	if err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := client.DeleteEnvironment(ctx, &appconfig.DeleteEnvironmentInput{ApplicationId: app.Id, EnvironmentId: env.Id})
		return err
	})
	strategy, err := client.CreateDeploymentStrategy(ctx, &appconfig.CreateDeploymentStrategyInput{
		Name: aws.String(name), DeploymentDurationInMinutes: aws.Int32(0), FinalBakeTimeInMinutes: 0,
		GrowthFactor: aws.Float32(100), ReplicateTo: types.ReplicateToNone,
	})
	if err != nil {
		t.Fatal(err)
	}
	deliveryCleanup(t, func(ctx context.Context) error {
		_, err := client.DeleteDeploymentStrategy(ctx, &appconfig.DeleteDeploymentStrategyInput{DeploymentStrategyId: strategy.Id})
		return err
	})
	fixture.environment, fixture.strategy = env.Id, strategy.Id
	return fixture
}

func (f *appConfigFixture) deploy(t *testing.T, ctx context.Context, body string) {
	t.Helper()
	version, err := f.client.CreateHostedConfigurationVersion(ctx, &appconfig.CreateHostedConfigurationVersionInput{
		ApplicationId: f.application, ConfigurationProfileId: f.profile, ContentType: aws.String("application/json"), Content: []byte(body),
	})
	if err != nil {
		t.Fatal(err)
	}
	f.versions = append(f.versions, version.VersionNumber)
	deployment, err := f.client.StartDeployment(ctx, &appconfig.StartDeploymentInput{
		ApplicationId: f.application, EnvironmentId: f.environment, ConfigurationProfileId: f.profile,
		ConfigurationVersion: aws.String(strconv.Itoa(int(version.VersionNumber))), DeploymentStrategyId: f.strategy,
	})
	if err != nil {
		t.Fatal(err)
	}
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for deployment.State != types.DeploymentStateComplete {
		switch deployment.State {
		case types.DeploymentStateRolledBack, types.DeploymentStateReverted:
			t.Fatalf("AppConfig deployment ended in %s", deployment.State)
		}
		select {
		case <-ctx.Done():
			t.Fatalf("waiting for AppConfig deployment in state %s: %v", deployment.State, ctx.Err())
		case <-ticker.C:
		}
		state, err := f.client.GetDeployment(ctx, &appconfig.GetDeploymentInput{
			ApplicationId: f.application, EnvironmentId: f.environment, DeploymentNumber: aws.Int32(deployment.DeploymentNumber),
		})
		if err != nil {
			t.Fatal(err)
		}
		deployment.State = state.State
	}
}
