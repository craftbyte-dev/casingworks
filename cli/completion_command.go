package cli

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/craftbyte-dev/casingworks/hygiene"
	"github.com/craftbyte-dev/casingworks/pest"
	"github.com/craftbyte-dev/casingworks/species"
	"github.com/craftbyte-dev/casingworks/store"
	"github.com/craftbyte-dev/casingworks/substrate"
)

func init() {
	register("completion", command{
		summary: "a shell completion script for bash, zsh or fish",
		usage:   "casingworks completion bash|zsh|fish",
		run:     completionCommand,
	})
	examples["completion"] = "casingworks completion bash"
}

// spaced escapes the spaces in a name for a shell word list.
func spaced(name string) string { return strings.ReplaceAll(name, " ", "\\ ") }

// optionValues are the words an option's value can complete to.
func optionValues() map[string][]string {
	stages := map[string]bool{}
	for _, s := range species.All() {
		for _, st := range s.Stages {
			stages[spaced(st.Name)] = true
		}
	}
	var stageNames, products, uses, pests, methods []string
	for s := range stages {
		stageNames = append(stageNames, s)
	}
	used := map[string]bool{}
	for _, p := range hygiene.All() {
		products = append(products, p.Key)
		for _, u := range p.Uses {
			if !used[u.Key] {
				used[u.Key] = true
				uses = append(uses, u.Key)
			}
		}
	}
	for _, p := range pest.All() {
		pests = append(pests, p.Key)
	}
	for _, m := range store.Methods {
		methods = append(methods, m.Key)
	}
	sort.Strings(stageNames)
	sort.Strings(uses)
	var meals []string
	for _, m := range substrate.Supplements() {
		meals = append(meals, m.Key)
	}
	return map[string][]string{
		"--species": species.Keys(), "--stage": stageNames, "--from": stageNames, "--product": products, "--use": uses,
		"--pest": pests, "--method": methods, "--units": {"metric", "us"}, "--sort": {"filled", "efficiency", "area"},
		"--pace": {"quick", "usual", "steady"}, "--series": {"bed", "air"}, "--meal": meals,
		"--at": {substrate.AtSpawning, substrate.AtCasing}, "--by": {"day", "customer"},
	}
}

// onlyFor names the commands an option's words belong to, where the same option means
// something else to another: --from is a stage to cycle, forecast and schedule, but a pick
// sheet to crew, a temperature to steam and a day to board.
var onlyFor = map[string][]string{
	"--from": {"cycle", "forecast", "schedule"},
	"--by":   {"orders"},
	"--at":   {"supplement"},
}

// valuesFor is the words each of a command's options completes to.
func valuesFor(cmd string, values map[string][]string) map[string][]string {
	out := map[string][]string{}
	for opt, words := range values {
		if cmds, ok := onlyFor[opt]; ok && !slices.Contains(cmds, cmd) {
			continue
		}
		out[opt] = words
	}
	return out
}

func optionWords(cmd string) string {
	var words []string
	for _, f := range optionsOf(cmd) {
		words = append(words, "--"+f.Name)
	}
	return strings.Join(words, " ")
}

// terms are the glossary's terms as one word each: explain reads a hyphen as a space, and
// a shell's word list cannot hold a space.
func terms() []string {
	out := make([]string, len(glossary))
	for i, t := range glossary {
		out[i] = strings.ReplaceAll(t.name, " ", "-")
	}
	return out
}

func completionCommand(e env, args []string) error {
	fs := flags("completion")
	shells, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(shells) != 1 {
		return usagef("name one shell: bash, zsh or fish")
	}
	names := Commands()
	values := optionValues()
	var b strings.Builder
	switch shells[0] {
	case "bash":
		b.WriteString("# casingworks completion for bash: source this file, or put it in bash_completion.d\n")
		b.WriteString("_casingworks() {\n  local cur=${COMP_WORDS[COMP_CWORD]} prev=${COMP_WORDS[COMP_CWORD-1]}\n")
		fmt.Fprintf(&b, "  if [ \"$COMP_CWORD\" -eq 1 ]; then\n    COMPREPLY=($(compgen -W %q -- \"$cur\"))\n    return\n  fi\n",
			strings.Join(append(names, "help", "version"), " "))
		fmt.Fprintf(&b, "  if [ \"${COMP_WORDS[1]}\" = help ]; then\n    COMPREPLY=($(compgen -W %q -- \"$cur\"))\n    return\n  fi\n",
			strings.Join(names, " "))
		fmt.Fprintf(&b, "  if [ \"${COMP_WORDS[1]}\" = explain ]; then\n    COMPREPLY=($(compgen -W %q -- \"$cur\"))\n    return\n  fi\n",
			strings.Join(terms(), " "))
		b.WriteString("  if [ \"${COMP_WORDS[1]}\" = record ] && [ \"$COMP_CWORD\" -eq 2 ]; then\n" +
			"    COMPREPLY=($(compgen -W \"fill pick empty\" -- \"$cur\"))\n    return\n  fi\n")
		// The case reads the command and the option before the word, so an option that
		// means one thing to one command completes only there.
		b.WriteString("  case \"${COMP_WORDS[1]} $prev\" in\n")
		opts := make([]string, 0, len(values))
		for k := range values {
			opts = append(opts, k)
		}
		sort.Strings(opts)
		for _, opt := range opts {
			pattern := fmt.Sprintf("*\" %s\"", opt)
			if cmds, ok := onlyFor[opt]; ok {
				var ps []string
				for _, c := range cmds {
					ps = append(ps, fmt.Sprintf("\"%s %s\"", c, opt))
				}
				pattern = strings.Join(ps, "|")
			}
			fmt.Fprintf(&b, "    %s) COMPREPLY=($(compgen -W %q -- \"$cur\")); return ;;\n", pattern, strings.Join(values[opt], " "))
		}
		b.WriteString("  esac\n  case ${COMP_WORDS[1]} in\n")
		for _, n := range names {
			fmt.Fprintf(&b, "    %s) opts=%q ;;\n", n, optionWords(n))
		}
		b.WriteString("    *) opts=\"\" ;;\n  esac\n")
		b.WriteString("  if [[ $cur == -* ]]; then\n    COMPREPLY=($(compgen -W \"$opts\" -- \"$cur\"))\n  else\n" +
			"    COMPREPLY=($(compgen -f -- \"$cur\"))\n  fi\n}\n")
		b.WriteString("complete -o filenames -F _casingworks casingworks\n")
	case "zsh":
		b.WriteString("#compdef casingworks\n# casingworks completion for zsh: put this file on your fpath as _casingworks\n")
		b.WriteString("_casingworks() {\n  local -a cmds\n  cmds=(\n")
		for _, n := range names {
			fmt.Fprintf(&b, "    %q\n", n+":"+strings.ReplaceAll(commands[n].summary, ":", ""))
		}
		b.WriteString("  )\n  if (( CURRENT == 2 )); then\n    _describe command cmds\n    return\n  fi\n  case $words[2] in\n")
		for _, n := range names {
			switch n {
			case "explain":
				fmt.Fprintf(&b, "    explain) _values term %s ;;\n", strings.Join(terms(), " "))
			case "record":
				fmt.Fprintf(&b, "    record) _arguments '1:what:(fill pick empty)' %s '*:file:_files' ;;\n", zshOptions(n, valuesFor(n, values)))
			default:
				fmt.Fprintf(&b, "    %s) _arguments %s '*:file:_files' ;;\n", n, zshOptions(n, valuesFor(n, values)))
			}
		}
		b.WriteString("  esac\n}\n_casingworks \"$@\"\n")
	case "fish":
		b.WriteString("# casingworks completion for fish: put this file in ~/.config/fish/completions\n")
		b.WriteString("complete -c casingworks -f\n")
		for _, n := range names {
			fmt.Fprintf(&b, "complete -c casingworks -n __fish_use_subcommand -a %s -d %q\n", n, commands[n].summary)
		}
		for _, n := range names {
			own := valuesFor(n, values)
			for _, f := range optionsOf(n) {
				line := fmt.Sprintf("complete -c casingworks -n '__fish_seen_subcommand_from %s' -l %s -d %q", n, f.Name, f.Usage)
				if v, ok := own["--"+f.Name]; ok {
					line += fmt.Sprintf(" -xa %q", strings.ReplaceAll(strings.Join(v, " "), "\\ ", "_"))
				}
				b.WriteString(line + "\n")
			}
		}
		b.WriteString("complete -c casingworks -n '__fish_seen_subcommand_from record' -a 'fill pick empty'\n")
		fmt.Fprintf(&b, "complete -c casingworks -n '__fish_seen_subcommand_from explain' -a %q\n", strings.Join(terms(), " "))
	default:
		return usagef("no completion for %q: bash, zsh or fish", shells[0])
	}
	_, err = fmt.Fprint(e.stdout, b.String())
	return err
}

func zshOptions(cmd string, values map[string][]string) string {
	var parts []string
	for _, f := range optionsOf(cmd) {
		u := strings.NewReplacer("'", "", "[", "(", "]", ")", ":", " ").Replace(f.Usage)
		spec := fmt.Sprintf("'--%s[%s]", f.Name, u)
		if v, ok := values["--"+f.Name]; ok {
			spec += fmt.Sprintf(":%s:(%s)", f.Name, strings.Join(v, " "))
		}
		parts = append(parts, spec+"'")
	}
	return strings.Join(parts, " ")
}
