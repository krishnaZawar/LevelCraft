package diagnostic

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_NewDiagnostic(t *testing.T) {
	msg := "info log"
	diag := NewDiagnostic(Level_Info, msg)

	expectedDiag := &Diagnostic{
		Level:   Level_Info,
		Message: msg,
	}

	assert.Equal(t, expectedDiag, diag)
}

func Test_ForAudience(t *testing.T) {
	diag := &Diagnostic{}
	diag = diag.ForAudience(Audience_Developer)

	expectedDiag := &Diagnostic{
		Audience: Audience_Developer,
	}

	assert.Equal(t, expectedDiag, diag)
}

func Test_ForGameobject(t *testing.T) {
	diag := &Diagnostic{}
	diag = diag.ForGameobject("obj123")

	expectedDiag := &Diagnostic{
		GameobjectID: "obj123",
	}

	assert.Equal(t, expectedDiag, diag)
}

func Test_ForComponent(t *testing.T) {
	diag := &Diagnostic{}
	diag = diag.ForComponent("comp")

	expectedDiag := &Diagnostic{
		ComponentName: "comp",
	}

	assert.Equal(t, expectedDiag, diag)
}

func Test_WithError(t *testing.T) {
	err := errors.New("error")

	diag := &Diagnostic{}
	diag = diag.WithError(err)

	expectedDiag := &Diagnostic{
		Err: err,
	}

	assert.Equal(t, expectedDiag, diag)
}

func Test_AtSource(t *testing.T) {
	diag := &Diagnostic{}
	diag = diag.AtSource("source")

	expectedDiag := &Diagnostic{
		Source: "source",
	}

	assert.Equal(t, expectedDiag, diag)
}
