package diagnostic

// The level of information in the Diagnostic
type Level string

const (
	Level_Info  Level = "info"
	Level_Warn  Level = "warn"
	Level_Error Level = "error"
)

// The audience of diagnostic information
type Audience string

const (
	Audience_User      Audience = "user"
	Audience_Developer Audience = "developer"
)

// The information that is propagated from the executors to the diagnostic handler for debugging
type Diagnostic struct {
	Level    Level    // level for diagnostic
	Audience Audience // audience of the diagnostic

	// source from which the error originated
	Source string // optional, can be the handler, generator, simulator, etc

	GameobjectID  string // id of the gameobject for which the diagnostic is sent
	ComponentName string // name of the component for which the diagnostic is sent

	Message string // message of the diagnostic
	Err     error  // error found during the diagnostic
}

// creates a new diagnostic for monitoring details
func NewDiagnostic(level Level, message string) *Diagnostic {
	return &Diagnostic{
		Level:   level,
		Message: message,
	}
}

// sets the audience for the diagnostic
func (d *Diagnostic) ForAudience(aud Audience) *Diagnostic {
	d.Audience = aud
	return d
}

// sets the gameobject for which the diagnostic is given
func (d *Diagnostic) ForGameobject(id string) *Diagnostic {
	d.GameobjectID = id
	return d
}

// sets the component for which the diagnostic is given
func (d *Diagnostic) ForComponent(name string) *Diagnostic {
	d.ComponentName = name
	return d
}

// sets the Error collected during the diagnostic, if any
func (d *Diagnostic) WithError(err error) *Diagnostic {
	d.Err = err
	return d
}

// sets the Source from where the diagnostic originated
func (d *Diagnostic) AtSource(source string) *Diagnostic {
	d.Source = source
	return d
}

// DiagnosticHandler is used to define how to handle the received Diagnostic for observability
type DiagnosticHandler interface {
	// handles the passed diagnostic for observability
	Handle(*Diagnostic)
}
