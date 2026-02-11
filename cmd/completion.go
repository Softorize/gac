package cmd

import "fmt"

// CompletionCmd generates shell completion scripts.
type CompletionCmd struct {
	Shell string `arg:"" help:"Shell type: bash, zsh, fish." enum:"bash,zsh,fish"`
}

// Run prints the completion script for the given shell.
func (c *CompletionCmd) Run(ctx *Context) error {
	switch c.Shell {
	case "bash":
		fmt.Print(bashCompletion)
	case "zsh":
		fmt.Print(zshCompletion)
	case "fish":
		fmt.Print(fishCompletion)
	}
	return nil
}

const bashCompletion = `# gac bash completion
_gac_completions() {
    local cur prev commands
    COMPREPLY=()
    cur="${COMP_WORDS[COMP_CWORD]}"
    prev="${COMP_WORDS[COMP_CWORD-1]}"

    commands="auth accounts properties streams report realtime funnel metadata audiences custom config version completion"

    if [[ ${COMP_CWORD} -eq 1 ]]; then
        COMPREPLY=($(compgen -W "${commands}" -- "${cur}"))
        return 0
    fi

    case "${COMP_WORDS[1]}" in
        auth)
            COMPREPLY=($(compgen -W "login logout status service-account" -- "${cur}"))
            ;;
        accounts)
            COMPREPLY=($(compgen -W "list get" -- "${cur}"))
            ;;
        properties)
            COMPREPLY=($(compgen -W "list get" -- "${cur}"))
            ;;
        streams)
            COMPREPLY=($(compgen -W "list get" -- "${cur}"))
            ;;
        report)
            COMPREPLY=($(compgen -W "run batch pivot" -- "${cur}"))
            ;;
        audiences)
            COMPREPLY=($(compgen -W "list get" -- "${cur}"))
            ;;
        custom)
            COMPREPLY=($(compgen -W "dimensions metrics" -- "${cur}"))
            ;;
        config)
            COMPREPLY=($(compgen -W "get set list path" -- "${cur}"))
            ;;
        completion)
            COMPREPLY=($(compgen -W "bash zsh fish" -- "${cur}"))
            ;;
    esac
}
complete -F _gac_completions gac
`

const zshCompletion = `#compdef gac

_gac() {
    local -a commands
    commands=(
        'auth:Manage authentication'
        'accounts:Manage GA4 accounts'
        'properties:Manage GA4 properties'
        'streams:Manage data streams'
        'report:Run GA4 reports'
        'realtime:Query realtime data'
        'funnel:Run funnel analysis'
        'metadata:List available dimensions and metrics'
        'audiences:Manage audiences'
        'custom:Manage custom dimensions and metrics'
        'config:Manage configuration'
        'version:Print version information'
        'completion:Generate shell completions'
    )

    _arguments -C \
        '(-a --account)'{-a,--account}'[GA4 account ID]:account:' \
        '(-p --property)'{-p,--property}'[GA4 property ID]:property:' \
        '--json[Output as JSON]' \
        '--plain[Output as plain TSV]' \
        '--color[Color mode]:mode:(auto always never)' \
        '(-v --verbose)'{-v,--verbose}'[Enable verbose output]' \
        '1:command:->cmd' \
        '*::arg:->args'

    case "$state" in
        cmd)
            _describe -t commands 'gac command' commands
            ;;
    esac
}

_gac "$@"
`

const fishCompletion = `# gac fish completion
complete -c gac -n '__fish_use_subcommand' -a 'auth' -d 'Manage authentication'
complete -c gac -n '__fish_use_subcommand' -a 'accounts' -d 'Manage GA4 accounts'
complete -c gac -n '__fish_use_subcommand' -a 'properties' -d 'Manage GA4 properties'
complete -c gac -n '__fish_use_subcommand' -a 'streams' -d 'Manage data streams'
complete -c gac -n '__fish_use_subcommand' -a 'report' -d 'Run GA4 reports'
complete -c gac -n '__fish_use_subcommand' -a 'realtime' -d 'Query realtime data'
complete -c gac -n '__fish_use_subcommand' -a 'funnel' -d 'Run funnel analysis'
complete -c gac -n '__fish_use_subcommand' -a 'metadata' -d 'List available dimensions and metrics'
complete -c gac -n '__fish_use_subcommand' -a 'audiences' -d 'Manage audiences'
complete -c gac -n '__fish_use_subcommand' -a 'custom' -d 'Manage custom dimensions and metrics'
complete -c gac -n '__fish_use_subcommand' -a 'config' -d 'Manage configuration'
complete -c gac -n '__fish_use_subcommand' -a 'version' -d 'Print version information'
complete -c gac -n '__fish_use_subcommand' -a 'completion' -d 'Generate shell completions'

# auth subcommands
complete -c gac -n '__fish_seen_subcommand_from auth' -a 'login' -d 'Authenticate via browser'
complete -c gac -n '__fish_seen_subcommand_from auth' -a 'logout' -d 'Remove stored credentials'
complete -c gac -n '__fish_seen_subcommand_from auth' -a 'status' -d 'Show auth status'
complete -c gac -n '__fish_seen_subcommand_from auth' -a 'service-account' -d 'Manage service accounts'

# report subcommands
complete -c gac -n '__fish_seen_subcommand_from report' -a 'run' -d 'Run a report'
complete -c gac -n '__fish_seen_subcommand_from report' -a 'batch' -d 'Run batch reports'
complete -c gac -n '__fish_seen_subcommand_from report' -a 'pivot' -d 'Run a pivot report'

# Global flags
complete -c gac -l account -s a -d 'GA4 account ID'
complete -c gac -l property -s p -d 'GA4 property ID'
complete -c gac -l json -d 'Output as JSON'
complete -c gac -l plain -d 'Output as plain TSV'
complete -c gac -l color -d 'Color mode' -a 'auto always never'
complete -c gac -l verbose -s v -d 'Enable verbose output'
`
