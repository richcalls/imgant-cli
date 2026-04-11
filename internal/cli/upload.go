package cli

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/richcalls/imgant-cli/internal/client"
	"github.com/richcalls/imgant-cli/internal/config"
)

func newUploadCmd() *cobra.Command {
	var (
		format  string
		jsonOut bool
		quiet   bool
		albumID int
	)

	cmd := &cobra.Command{
		Use:   "upload <file>",
		Short: "Upload an image to ImgAnt and print the public URL",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := config.Resolve()
			if err != nil {
				return err
			}

			var targetAlbumID *int
			if cmd.Flags().Changed("album-id") {
				if albumID <= 0 {
					return fmt.Errorf("--album-id must be a positive integer")
				}
				targetAlbumID = &albumID
			}

			c := client.New(r.Endpoint, r.APIKey)
			result, err := c.Upload(args[0], targetAlbumID)
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			if jsonOut {
				data, err := json.MarshalIndent(result, "", "  ")
				if err != nil {
					return err
				}
				fmt.Fprintln(out, string(data))
				return nil
			}

			effectiveFormat := format
			if effectiveFormat == "" {
				effectiveFormat = r.Format
			}

			var line string
			switch effectiveFormat {
			case "url", "":
				line = result.URL
			case "markdown", "md":
				line = result.Markdown
			case "html":
				line = result.HTML
			case "bbcode":
				line = result.BBCode
			default:
				return fmt.Errorf("unknown --format %q (allowed: url, markdown, html, bbcode)", effectiveFormat)
			}

			fmt.Fprintln(out, line)
			if !quiet {
				_ = quiet // reserved for future warnings
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&format, "format", "f", "", "output format: url|markdown|html|bbcode (default url)")
	cmd.Flags().IntVar(&albumID, "album-id", 0, "optional target album ID")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "emit full JSON response")
	cmd.Flags().BoolVarP(&quiet, "quiet", "q", false, "suppress non-essential output")
	return cmd
}
