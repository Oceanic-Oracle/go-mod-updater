package models

type Dependency struct {
	Path    string
	Current string
	Latest  string
}

type Report struct {
	ModuleName string
	GoVersion  string
	FilePath   string
	Updatable  []Dependency
}
