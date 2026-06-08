package models

type ResizeConfig struct {
	SourcePath string
	SourceDir  string
	TargetDir  string

	Width  int
	Height int

	Format  string
	Quality int
}
