package packager

import "text/template"

// installProfile and removeProfile go to the top of the package's own scripts. Each part
// runs in a subshell of which nothing is reported, so it can neither end the script nor
// make the installation fail.

var installProfile = template.Must(template.New("postinst").Parse(`
# Ubuntu 24.04 opens web windows only in programs with an AppArmor profile, so wails3 has
# this package bring one.
{{range .Programs}}(
	file=/etc/apparmor.d/{{.File}}
	# Later releases have one for bwrap, which makes the sandbox of a web window.
	grep -qsE '^[[:space:]]*profile[[:space:]].*/usr/bin/bwrap"?([[:space:]{]|$)' /etc/apparmor.d/* && exit
	new=$(mktemp) || exit
	cat > "$new" << 'END'
# The package {{$.Package}} replaces this file. Changes go to local/{{.File}}.
# {{.Path}} stays unconfined, and it and the programs it starts
# may create user namespaces, as every program could before. A star in the path lets any
# other profile for it go first.
abi <abi/4.0>,
include <tunables/global>

profile "{{.File}}" "{{.Pattern}}" flags=(unconfined) {
  userns,

  include if exists <local/{{.File}}>
}
END
	# AppArmor 3 cannot read this, and its service would fail at the next start.
	if apparmor_parser -Q -K "$new"; then
		install -m 644 "$new" "$file"
		aa-enabled --quiet && apparmor_parser -r -T -W "$file"
	fi
	rm -f "$new"
) > /dev/null 2>&1 || :
{{end}}
`))

var removeProfile = template.Must(template.New("postrm").Parse(`
# Removes the AppArmor profile that postinst has added.
{{range .Programs}}(
	file=/etc/apparmor.d/{{.File}}
	[ -e "$file" ] || exit
	case $1 in
	upgrade) ;; # The new version writes its own. Until then a running program needs this one.
	remove | purge | disappear) apparmor_parser -R "$file" ;;
	*) exit ;;
	esac
	rm -f "$file"
) > /dev/null 2>&1 || :
{{end}}
`))
