package main

// systemdUnit is the service on Linux. It is the unit the service package
// writes by default except for its last line: that one names
// multi-user.target, which only the systemd of the whole system has. The
// systemd of a user has no such target, so the gateway would run after an
// install but not after a reboot.
const systemdUnit = `[Unit]
Description={{Description}}
ConditionFileIsExecutable={{Path | cmdEscape}}

[Service]
StartLimitInterval=5
StartLimitBurst=10
ExecStart={{Path | cmdEscape}}{{range Arguments}} {{. | cmd}}{{end}}
{{if OutputFileSupport}}StandardOutput=file:{{LogDirectory}}/{{Name}}.out
StandardError=file:{{LogDirectory}}/{{Name}}.err
{{end}}Restart={{Restart}}
RestartSec=120
EnvironmentFile=-/etc/sysconfig/{{Name}}

[Install]
WantedBy=default.target
`
