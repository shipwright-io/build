// Copyright The Shipwright Contributors
//
// SPDX-License-Identifier: Apache-2.0

package resources

import (
	"testing"

	pipelineapi "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"

	buildapi "github.com/shipwright-io/build/pkg/apis/build/v1beta1"
)

func TestGetImageVulnerabilitiesResultMalformed(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  []buildapi.Vulnerability
	}{
		{input: "CVE-1:H,", want: []buildapi.Vulnerability{{ID: "CVE-1", Severity: buildapi.High}}},
		{input: "CVE-1", want: []buildapi.Vulnerability{{ID: "CVE-1", Severity: buildapi.Unknown}}},
		{input: "CVE-1:H,CVE-2", want: []buildapi.Vulnerability{{ID: "CVE-1", Severity: buildapi.High}, {ID: "CVE-2", Severity: buildapi.Unknown}}},
		{input: ",", want: nil},
	} {
		got := getImageVulnerabilitiesResult(pipelineapi.TaskRunResult{Value: pipelineapi.ParamValue{Type: pipelineapi.ParamTypeString, StringVal: tc.input}})
		if len(got) != len(tc.want) {
			t.Fatalf("input %q: got %+v, want %+v", tc.input, got, tc.want)
		}
		for i := range tc.want {
			if got[i] != tc.want[i] {
				t.Fatalf("input %q: got %+v, want %+v", tc.input, got, tc.want)
			}
		}
	}
}
