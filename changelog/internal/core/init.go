package core

// Init returns a new changelog: the header and an empty Unreleased section.
func Init() string {
	return `# Changelog

All notable changes to this project are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/).

## [Unreleased]
`
}
