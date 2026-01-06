# semver-bump

Calculate next semantic version by analyzing conventional commit messages since last git tag

## Features

- Parse conventional commit messages (feat:, fix:, BREAKING CHANGE:, etc.)
- Automatically determine if next version should be major, minor, or patch
- Support custom commit message patterns via regex configuration
- Find latest git tag and analyze commits since that tag
- Preview next version without creating tag (dry-run mode)
- Output version in multiple formats (plain, JSON, shell export)
- Handle pre-release versions (alpha, beta, rc)
- Support monorepo scenarios with tag prefixes (v1.2.3, api/v1.2.3)
- Exit codes for CI/CD integration (0=patch, 1=minor, 2=major)
- Validate current version format before calculating next
- Option to include/exclude merge commits
- Configurable commit message scope (all commits vs. specific paths)

## How to Use

Use this project when you need to:

- Quickly solve problems related to semver-bump
- Integrate go functionality into your workflow
- Learn how go handles common patterns

## Installation

```bash
# Clone the repository
git clone https://github.com/KurtWeston/semver-bump.git
cd semver-bump

# Install dependencies
go build
```

## Usage

```bash
./main
```

## Built With

- go

## Dependencies

- `github.com/Masterminds/semver/v3`
- `github.com/spf13/cobra`

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
