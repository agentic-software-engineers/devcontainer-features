package check

import (
	"os"
	"path/filepath"
	"testing"
)

// serverLogs writes a server's logs where every named extension activated and logged at info level,
// and returns their folder.
func serverLogs(t *testing.T, ids ...string) string {
	t.Helper()
	logs := t.TempDir()
	writeFile(t, logs, "remoteagent.log",
		"2026-01-01 00:00:00.000 [info] [::1][a1b2c3d4][ExtensionHostConnection] <7> Launched Extension Host Process.\n")
	records := ""
	// Record each extension's activation and give it a log of its own
	for _, id := range ids {
		records += "2026-01-01 00:00:01.000 [info] ExtensionService#_doActivateExtension " + id + ", startup: true, activationEvent: '*'\n"
		writeFile(t, logs, "exthost1/"+id+"/Tool.log", "2026-01-01 00:00:02.000 [info] Started\n")
	}
	writeFile(t, logs, "exthost1/remoteexthost.log", records)
	return logs
}

// appendLine adds a line to a log below the logs folder.
func appendLine(t *testing.T, logs, name, line string) {
	t.Helper()
	path := filepath.Join(logs, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.WriteString(line + "\n"); err != nil {
		t.Fatal(err)
	}
}

// known accepts one exact error message of one extension.
func known(extension, message string) []Accepted {
	return []Accepted{{Extension: extension, Message: message, Reason: "A reason for the example."}}
}

// Extensions that activated with clean logs pass.
func TestExtensionsAcceptCleanLogs(t *testing.T) {
	logs := serverLogs(t, "example.tool", "example.other")

	problems := Extensions(logs, []string{"example.tool", "example.other"}, nil, nil)

	expect(t, problems)
}

// An extension absent from the activation records is named.
func TestExtensionsNameAMissingActivation(t *testing.T) {
	logs := serverLogs(t, "example.tool")

	problems := Extensions(logs, []string{"example.tool", "example.other"}, nil, nil)

	expect(t, problems, "example.other: did not activate")
}

// An extension whose activation failed is named.
func TestExtensionsNameAFailedActivation(t *testing.T) {
	logs := serverLogs(t, "example.tool")
	appendLine(t, logs, "exthost1/remoteexthost.log", "2026-01-01 00:00:03.000 [error] Activating extension example.tool failed due to an error:")

	problems := Extensions(logs, []string{"example.tool"}, nil, nil)

	expect(t, problems, "example.tool: failed to activate")
}

// An extension host that exits with an error code or a signal is named, with the server's line.
func TestExtensionsNameAHostExit(t *testing.T) {
	logs := serverLogs(t, "example.tool")
	appendLine(t, logs, "remoteagent.log", "2026-01-01 00:00:04.000 [info] [::1][a1b2c3d4][ExtensionHostConnection] <7> Extension Host Process exited with code: 1, signal: null.")
	appendLine(t, logs, "remoteagent.log", "2026-01-01 00:00:05.000 [info] [::1][a1b2c3d4][ExtensionHostConnection] <8> Extension Host Process exited with code: null, signal: SIGSEGV.")

	problems := Extensions(logs, []string{"example.tool"}, nil, nil)

	expect(t, problems,
		"the extension host exited: <7> Extension Host Process exited with code: 1, signal: null.",
		"the extension host exited: <8> Extension Host Process exited with code: null, signal: SIGSEGV.")
}

// An extension host that exits cleanly passes.
func TestExtensionsAcceptACleanHostExit(t *testing.T) {
	logs := serverLogs(t, "example.tool")
	appendLine(t, logs, "remoteagent.log", "2026-01-01 00:00:04.000 [info] [::1][a1b2c3d4][ExtensionHostConnection] <7> Extension Host Process exited with code: 0, signal: null.")

	problems := Extensions(logs, []string{"example.tool"}, nil, nil)

	expect(t, problems)
}

// An error line in an extension's own log is named, with the line.
func TestExtensionsNameAnErrorLine(t *testing.T) {
	logs := serverLogs(t, "example.tool")
	appendLine(t, logs, "exthost1/example.tool/Tool.log", "2026-01-01 00:00:05.000 [error] Could not start the language server")

	problems := Extensions(logs, []string{"example.tool"}, nil, nil)

	expect(t, problems, "example.tool: logs an error: 2026-01-01 00:00:05.000 [error] Could not start the language server")
}

// The check reads the own logs of the extensions it names.
func TestExtensionsReadTheNamedExtensionsLogs(t *testing.T) {
	logs := serverLogs(t, "example.tool")
	appendLine(t, logs, "exthost1/example.builtin/Builtin.log", "2026-01-01 00:00:05.000 [error] Error: getaddrinfo EAI_AGAIN telemetry.example.com")

	problems := Extensions(logs, []string{"example.tool"}, nil, nil)

	expect(t, problems)
}

// An extension the host records in the casing of its manifest counts as activated.
func TestExtensionsMatchTheActivationInAnyCasing(t *testing.T) {
	logs := serverLogs(t, "Example.Tool")

	problems := Extensions(logs, []string{"example.tool"}, nil, nil)

	expect(t, problems)
}

// An extension that starts on a command passes on its install and logs.
func TestExtensionsAcceptAnExtensionThatStartsOnACommand(t *testing.T) {
	logs := serverLogs(t, "example.tool")

	problems := Extensions(logs, []string{"example.tool"}, []string{"example.other"}, nil)

	expect(t, problems)
}

// An error line in the log of an extension that starts on a command is named.
func TestExtensionsNameAnErrorLineOfAnExtensionThatStartsOnACommand(t *testing.T) {
	logs := serverLogs(t, "example.tool")
	appendLine(t, logs, "exthost1/example.other/Other.log", "2026-01-01 00:00:05.000 [error] Could not load")

	problems := Extensions(logs, []string{"example.tool"}, []string{"example.other"}, nil)

	expect(t, problems, "example.other: logs an error: 2026-01-01 00:00:05.000 [error] Could not load")
}

// An error line in a log kept in the casing of the extension's manifest is named.
func TestExtensionsNameAnErrorLineInAnyCasing(t *testing.T) {
	logs := serverLogs(t, "example.tool")
	appendLine(t, logs, "exthost1/Example.Tool/Tool.log", "2026-01-01 00:00:05.000 [error] Could not load")

	problems := Extensions(logs, []string{"example.tool"}, nil, nil)

	expect(t, problems, "example.tool: logs an error: 2026-01-01 00:00:05.000 [error] Could not load")
}

// An accepted error line of its extension passes.
func TestExtensionsAcceptAnAcceptedLine(t *testing.T) {
	logs := serverLogs(t, "example.tool")
	appendLine(t, logs, "exthost1/example.tool/Tool.log", "2026-01-01 00:00:05.000 [error] Known message")

	problems := Extensions(logs, []string{"example.tool"}, nil, known("example.tool", "Known message"))

	expect(t, problems)
}

// Each accepted entry has to match a line, so the list stays current.
func TestExtensionsNameAStaleEntry(t *testing.T) {
	logs := serverLogs(t, "example.tool")

	problems := Extensions(logs, []string{"example.tool"}, nil, known("example.tool", "Known message"))

	expect(t, problems, "example.tool: the accepted line is stale: Known message")
}

// An accepted message counts for its own extension, and the same line of another extension is named.
func TestExtensionsAcceptALineForItsOwnExtension(t *testing.T) {
	logs := serverLogs(t, "example.tool", "example.other")
	appendLine(t, logs, "exthost1/example.tool/Tool.log", "2026-01-01 00:00:05.000 [error] Known message")
	appendLine(t, logs, "exthost1/example.other/Tool.log", "2026-01-01 00:00:05.000 [error] Known message")

	problems := Extensions(logs, []string{"example.tool", "example.other"}, nil, known("example.tool", "Known message"))

	expect(t, problems, "example.other: logs an error: 2026-01-01 00:00:05.000 [error] Known message")
}

// A line that holds more than the accepted message is named.
func TestExtensionsMatchTheExactMessage(t *testing.T) {
	logs := serverLogs(t, "example.tool")
	appendLine(t, logs, "exthost1/example.tool/Tool.log", "2026-01-01 00:00:05.000 [error] Known message and more")

	problems := Extensions(logs, []string{"example.tool"}, nil, known("example.tool", "Known message"))

	expect(t, problems,
		"example.tool: logs an error: 2026-01-01 00:00:05.000 [error] Known message and more",
		"example.tool: the accepted line is stale: Known message")
}

// An empty list of accepted lines reads as an empty list.
func TestReadAcceptedReadsAnEmptyList(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "accepted.json", "[]")

	entries, err := ReadAccepted(filepath.Join(dir, "accepted.json"))

	if err != nil || len(entries) != 0 {
		t.Errorf("ReadAccepted = %v, %v, want an empty list", entries, err)
	}
}

// Each accepted entry needs a reason.
func TestReadAcceptedAsksForAReason(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "accepted.json", `[{ "extension": "example.tool", "message": "Known message", "reason": " " }]`)

	_, err := ReadAccepted(filepath.Join(dir, "accepted.json"))

	if err == nil || err.Error() != "example.tool: the accepted line needs a reason: Known message" {
		t.Errorf("ReadAccepted error = %v, want the entry named", err)
	}
}

// The accepted lines of every feature carry a reason.
func TestReadAcceptedReadsTheRepository(t *testing.T) {
	paths, _ := filepath.Glob(filepath.Join("..", "..", "test", "*", "extensions-accepted.json"))

	// Read each feature's accepted lines
	for _, path := range paths {
		_, err := ReadAccepted(path)

		if err != nil {
			t.Error(err)
		}
	}
}
