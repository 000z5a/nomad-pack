// Copyright IBM Corp. 2023, 2026
// SPDX-License-Identifier: MPL-2.0

package job

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/hashicorp/nomad/api"
	"github.com/shoenig/test/must"

	"github.com/hashicorp/nomad-pack/internal/testui"
)

func TestNextPeriodicLaunch(t *testing.T) {
	newJob := func(timeZone string) *api.Job {
		job := api.NewServiceJob("test", "test", "global", 50)
		spec := "0 0 * * *"
		job.AddPeriodicConfig(&api.PeriodicConfig{Spec: &spec, TimeZone: &timeZone})
		job.Canonicalize()
		return job
	}

	t.Run("run", func(t *testing.T) {
		var out bytes.Buffer
		ui := testui.NonInteractiveTestUI(context.Background(), &out, &out)
		(&Runner{}).handlePeriodicJobResponse(ui, newJob("UTC"))
		must.StrContains(t, out.String(), "Approximate next launch time: ")
	})

	// The time zone is valid for the server, but may be unknown on this machine.
	t.Run("run with unknown time zone", func(t *testing.T) {
		var out bytes.Buffer
		ui := testui.NonInteractiveTestUI(context.Background(), &out, &out)
		(&Runner{}).handlePeriodicJobResponse(ui, newJob("Not/AZone"))
		must.StrContains(t, out.String(), "Invalid time zone: ")
	})

	t.Run("plan", func(t *testing.T) {
		var out bytes.Buffer
		ui := testui.NonInteractiveTestUI(context.Background(), &out, &out)
		next := time.Now().Add(time.Hour)
		formatDryRun(&api.JobPlanResponse{NextPeriodicLaunch: next}, newJob("UTC"), ui)
		must.StrContains(t, out.String(), "next periodic launch would be at "+formatTime(next))
	})

	t.Run("plan without next launch", func(t *testing.T) {
		var out bytes.Buffer
		ui := testui.NonInteractiveTestUI(context.Background(), &out, &out)
		formatDryRun(&api.JobPlanResponse{}, newJob("UTC"), ui)
		must.StrNotContains(t, out.String(), "next periodic launch")
	})
}
