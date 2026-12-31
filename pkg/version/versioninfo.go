package version

import (
	_ "embed"
)

const (
	name string = "policy"
	desc string = "Open Policy Containers CLI"
	url  string = "https://openpolicycontainers.com"
)

//go:embed art.txt
var asciiArt string

// values set by linker using ldflag -X.
//
//nolint:gochecknoglobals // set by linker
var (
	gitVersion string
	gitCommit  string
	buildDate  string
)

func GetVersionInfo() *Info {
	vi := getVersionInfo(
		WithName(name),
		WithDesc(desc),
		WithURL(url),
		WithAsciiArt(asciiArt),
	)

	if gitVersion != "" {
		vi.GitVersion = gitVersion
	}

	if gitCommit != "" {
		vi.GitCommit = gitCommit
	}

	if buildDate != "" {
		vi.BuildDate = buildDate
	}

	return &vi
}

type Option func(i *Info)

func WithName(name string) Option {
	return func(i *Info) {
		i.Name = name
	}
}

func WithDesc(desc string) Option {
	return func(i *Info) {
		i.Desc = desc
	}
}

func WithURL(url string) Option {
	return func(i *Info) {
		i.URL = url
	}
}

func WithGitVersion(ver string) Option {
	return func(i *Info) {
		i.GitVersion = ver
	}
}

func WithGitCommit(commit string) Option {
	return func(i *Info) {
		i.GitCommit = commit
	}
}

func WithBuildDate(date string) Option {
	return func(i *Info) {
		i.BuildDate = date
	}
}

func WithAsciiArt(art string) Option {
	return func(i *Info) {
		i.AsciiArt = art
	}
}
