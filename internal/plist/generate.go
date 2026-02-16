package plist

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/tyroneavnit/crn/internal/schedule"
)

const plistTemplate = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>{{.Label}}</string>
	<key>ProgramArguments</key>
	<array>
		<string>/usr/bin/env</string>
		<string>-u</string>
		<string>CLAUDECODE</string>
		<string>-u</string>
		<string>CLAUDE_CODE_SESSION</string>
		<string>/bin/bash</string>
		<string>-c</string>
		<string>{{.Command}}</string>
	</array>
	<key>EnvironmentVariables</key>
	<dict>
		<key>PATH</key>
		<string>{{.EnvPATH}}</string>
		<key>HOME</key>
		<string>{{.EnvHOME}}</string>
	</dict>
{{- if .IsInterval}}
	<key>StartInterval</key>
	<integer>{{.Interval}}</integer>
{{- end}}
{{- range .Calendars}}
	<key>StartCalendarInterval</key>
	<dict>
{{- if .Weekday}}
		<key>Weekday</key>
		<integer>{{.WeekdayVal}}</integer>
{{- end}}
{{- if .Hour}}
		<key>Hour</key>
		<integer>{{.HourVal}}</integer>
{{- end}}
{{- if .Minute}}
		<key>Minute</key>
		<integer>{{.MinuteVal}}</integer>
{{- end}}
	</dict>
{{- end}}
	<key>StandardOutPath</key>
	<string>{{.LogPath}}</string>
	<key>StandardErrorPath</key>
	<string>{{.LogPath}}</string>
	<key>RunAtLoad</key>
	<false/>
</dict>
</plist>
`

// For multiple calendar entries, launchd uses an array
const plistTemplateMultiCal = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>{{.Label}}</string>
	<key>ProgramArguments</key>
	<array>
		<string>/usr/bin/env</string>
		<string>-u</string>
		<string>CLAUDECODE</string>
		<string>-u</string>
		<string>CLAUDE_CODE_SESSION</string>
		<string>/bin/bash</string>
		<string>-c</string>
		<string>{{.Command}}</string>
	</array>
	<key>EnvironmentVariables</key>
	<dict>
		<key>PATH</key>
		<string>{{.EnvPATH}}</string>
		<key>HOME</key>
		<string>{{.EnvHOME}}</string>
	</dict>
	<key>StartCalendarInterval</key>
	<array>
{{- range .Calendars}}
		<dict>
{{- if .Weekday}}
			<key>Weekday</key>
			<integer>{{.WeekdayVal}}</integer>
{{- end}}
{{- if .Hour}}
			<key>Hour</key>
			<integer>{{.HourVal}}</integer>
{{- end}}
{{- if .Minute}}
			<key>Minute</key>
			<integer>{{.MinuteVal}}</integer>
{{- end}}
		</dict>
{{- end}}
	</array>
	<key>StandardOutPath</key>
	<string>{{.LogPath}}</string>
	<key>StandardErrorPath</key>
	<string>{{.LogPath}}</string>
	<key>RunAtLoad</key>
	<false/>
</dict>
</plist>
`

type calendarData struct {
	Weekday    bool
	WeekdayVal int
	Hour       bool
	HourVal    int
	Minute     bool
	MinuteVal  int
}

type plistData struct {
	Label      string
	Command    string
	IsInterval bool
	Interval   int
	Calendars  []calendarData
	LogPath    string
	EnvPATH    string
	EnvHOME    string
}

func Label(name string) string {
	return fmt.Sprintf("com.crn.%s", name)
}

func PlistPath(name string) string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", Label(name)+".plist")
}

func LogPath(name string) string {
	return filepath.Join(os.TempDir(), fmt.Sprintf("crn-%s.log", name))
}

func Generate(name, command string, sched *schedule.Schedule) (string, error) {
	data := plistData{
		Label:   Label(name),
		Command: escapeXML(command),
		LogPath: LogPath(name),
		EnvPATH: getUserPATH(),
		EnvHOME: getUserHOME(),
	}

	var tmplStr string

	switch sched.Type {
	case schedule.TypeInterval:
		data.IsInterval = true
		data.Interval = sched.Interval
		tmplStr = plistTemplate
	case schedule.TypeCalendar:
		for _, cal := range sched.Calendars {
			cd := calendarData{}
			if cal.Hour != nil {
				cd.Hour = true
				cd.HourVal = *cal.Hour
			}
			if cal.Minute != nil {
				cd.Minute = true
				cd.MinuteVal = *cal.Minute
			}
			if cal.Weekday != nil {
				cd.Weekday = true
				cd.WeekdayVal = *cal.Weekday
			}
			data.Calendars = append(data.Calendars, cd)
		}
		if len(data.Calendars) > 1 {
			tmplStr = plistTemplateMultiCal
		} else {
			tmplStr = plistTemplate
		}
	}

	tmpl, err := template.New("plist").Parse(tmplStr)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	var buf strings.Builder
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

func Write(name, command string, sched *schedule.Schedule) (string, error) {
	content, err := Generate(name, command, sched)
	if err != nil {
		return "", err
	}

	path := PlistPath(name)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create LaunchAgents directory: %w", err)
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("failed to write plist: %w", err)
	}

	return path, nil
}

func Remove(name string) error {
	path := PlistPath(name)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove plist: %w", err)
	}
	return nil
}

func getUserPATH() string {
	// Try to get the user's full PATH from their login shell
	// launchd runs with a minimal PATH, so we capture the real one
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/zsh"
	}
	out, err := exec.Command(shell, "-l", "-c", "echo $PATH").Output()
	if err == nil {
		p := strings.TrimSpace(string(out))
		if p != "" {
			return p
		}
	}
	// Fallback: ensure homebrew and local bin are included
	return "/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin:" + os.Getenv("HOME") + "/.local/bin"
}

func getUserHOME() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return os.Getenv("HOME")
	}
	return home
}

func escapeXML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	s = strings.ReplaceAll(s, "'", "&apos;")
	return s
}
