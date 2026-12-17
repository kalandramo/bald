package cobramcp

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestBuildCommandArgs_OmittedBoolKeepsDefault(t *testing.T) {
	input := makeFlatInput([]string{"deploy"}, map[string]any{"other": "x"}, []string{"enabled", "other"}, nil)
	require.Equal(t, []string{"deploy", "--other", "x"}, buildCommandArgs(input))
}

func TestBooleanFlagExplicitFalseAndOmittedDefaults(t *testing.T) {
	for _, defaultValue := range []bool{false, true} {
		for _, tc := range []struct {
			name     string
			provided bool
			value    bool
		}{{name: "omitted"}, {name: "true", provided: true, value: true}, {name: "false", provided: true, value: false}} {
			t.Run(tc.name+fmt.Sprint("/default-", defaultValue), func(t *testing.T) {
				root := &cobra.Command{Use: "demo", Run: func(*cobra.Command, []string) {}}
				root.Flags().Bool("enabled", defaultValue, "enabled")
				var args []string
				if tc.provided {
					args = buildFlagArgs(map[string]any{"enabled": tc.value})
				}
				root.SetArgs(args)
				require.NoError(t, root.Execute())
				got, err := root.Flags().GetBool("enabled")
				require.NoError(t, err)
				want := defaultValue
				if tc.provided {
					want = tc.value
				}
				require.Equal(t, want, got)
			})
		}
	}
}

func TestJSONAnnotatedStringFlagReceivesOneJSONValue(t *testing.T) {
	for _, value := range []any{map[string]any{"name": "demo", "count": 2}, []any{"a", "b"}} {
		t.Run(fmt.Sprintf("%T", value), func(t *testing.T) {
			root := &cobra.Command{Use: "demo", Run: func(*cobra.Command, []string) {}}
			input := ""
			root.Flags().StringVar(&input, "input", "", "input")
			root.SetArgs(buildFlagArgs(map[string]any{"input": value}, map[string]struct{}{"input": {}}))
			require.NoError(t, root.Execute())
			want, err := json.Marshal(value)
			require.NoError(t, err)
			require.JSONEq(t, string(want), input)
		})
	}
}

func TestExecSubprocess_CanceledContextIsNotSuccess(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("depends on /bin/sh")
	}
	overrideExecutable(t, "/bin/sh")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := execSubprocess(ctx, []string{"-c", "exit 0"})
	require.ErrorIs(t, err, context.Canceled)
}

func TestExecSubprocess_CanceledChildThatHandlesSIGTERMIsNotSuccess(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("depends on /bin/sh")
	}
	overrideExecutable(t, "/bin/sh")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := execSubprocess(ctx, []string{"-c", "trap 'exit 0' TERM; while :; do sleep 0.05; done"})
		done <- err
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(3 * time.Second):
		t.Fatal("subprocess did not stop after cancellation")
	}
}

func TestBuildFlagArgs_JSONAnnotatedStringFlags(t *testing.T) {
	jsonFlags := map[string]struct{}{"input": {}}
	require.Equal(t, []string{"--input", `{"count":2,"name":"demo"}`}, buildFlagArgs(map[string]any{"input": map[string]any{"name": "demo", "count": 2}}, jsonFlags))
	require.Equal(t, []string{"--input", `["a","b"]`}, buildFlagArgs(map[string]any{"input": []any{"a", "b"}}, jsonFlags))
	require.Equal(t, []string{"--labels", "team=core"}, buildFlagArgs(map[string]any{"labels": map[string]any{"team": "core"}}))
}

func TestBuildFlatSchema_TracksJSONEncodedStringFlags(t *testing.T) {
	root := &cobra.Command{Use: "demo"}
	child := &cobra.Command{Use: "run", Run: func(*cobra.Command, []string) {}}
	child.Flags().String("input", "", "input")
	child.Flags().Lookup("input").Annotations = map[string][]string{"jsonschema": {`{"type":"object"}`}}
	root.AddCommand(child)
	_, meta, err := (Selector{}).buildFlatSchema(child)
	require.NoError(t, err)
	_, ok := meta.jsonFlagNames["input"]
	require.True(t, ok)
}

func TestExecSubprocess_OutputLimitsAndExitStatus(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("依赖 /bin/sh")
	}
	overrideExecutable(t, "/bin/sh")
	out, err := execSubprocessWithLimit(context.Background(), []string{"-c", "printf 123456789; printf abcdefghi >&2; exit 7"}, 4)
	require.NoError(t, err)
	require.Equal(t, "1234", out.StdOut)
	require.True(t, out.StdOutTruncated)
	require.Equal(t, "abcd", out.StdErr)
	require.True(t, out.StdErrTruncated)
	require.Equal(t, 7, out.ExitCode)
}

func TestTruncatedJSONOutputIsNotPresentedAsCompleteData(t *testing.T) {
	result := toolOutputToResult(ToolOutput{StdOut: `{"ok":true}`, StdOutTruncated: true}, toolMeta{outputJSON: true})
	require.Contains(t, result.Content[0].(mcp.TextContent).Text, "stdout truncated")
	var structured toolStructuredContent
	structuredBytes, err := json.Marshal(result.StructuredContent)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(structuredBytes, &structured))
	require.Nil(t, structured.Data)
	require.Contains(t, structured.Warning, "truncated")
}

func TestManifestSearchFiltersAndPaginatesRegisteredDefinitions(t *testing.T) {
	root := manifestTree("demo")
	c := &Config{}
	require.NoError(t, c.registerTools(root))
	data, err := manifestSearch(c.tools, c.toolMetas, "tools://manifest/search?q=demo&offset=0&limit=1")
	require.NoError(t, err)
	var page manifestSearchPage
	require.NoError(t, json.Unmarshal(data, &page))
	require.Equal(t, 2, page.Total)
	require.Len(t, page.Tools, 1)
	require.NotNil(t, page.NextOffset)
	var first mcp.Tool
	require.NoError(t, json.Unmarshal(page.Tools[0], &first))
	require.Equal(t, c.tools[0].Name, first.Name)
	filtered, err := manifestSearch(c.tools, c.toolMetas, "tools://manifest/search?path=get")
	require.NoError(t, err)
	require.Contains(t, string(filtered), "demo_get")
	require.NotContains(t, string(filtered), "demo_list")
}
