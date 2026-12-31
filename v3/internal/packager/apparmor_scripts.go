package packager

import "text/template"

// These go to the top of the package's own scripts. Nothing is reported, and nothing in them
// can end the script or make the installation fail.

var installProfile = template.Must(template.New("postinst").Parse(`
# Ubuntu 24.04 opens web windows only in programs with an AppArmor profile, so wails3 has
# this package bring one.
{{range .Programs}}(
	file=/etc/apparmor.d/{{.File}}
	# Later releases have one for bwrap, which makes the sandbox of a web window.
	grep -qs '^bwrap (' /sys/kernel/security/apparmor/profiles && exit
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

// An update removes the file before dpkg unpacks the new version, which may have a file of
// this name itself.
var updateProfile = template.Must(template.New("prerm").Parse(`
# The new version brings its own AppArmor profile, if it needs one. Until then this one
# stays loaded, because the program may be running.
{{range .Programs}}[ "$1" != upgrade ] || rm -f /etc/apparmor.d/{{.File}} 2> /dev/null || :
{{end}}
`))

var removeProfile = template.Must(template.New("postrm").Parse(`
# Removes the AppArmor profile that postinst has added.
{{range .Programs}}(
	file=/etc/apparmor.d/{{.File}}
	case $1 in
	remove | purge | disappear) [ -e "$file" ] && apparmor_parser -R "$file" ;;
	*) exit ;;
	esac
	rm -f "$file"
) > /dev/null 2>&1 || :
{{end}}
`))
