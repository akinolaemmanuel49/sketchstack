package cmd

import (
	"fmt"
	"net/http"

	"github.com/akinolaemmanuel49/sketchstack/internal/server"
	"github.com/spf13/cobra"
)

var (
	servePort       int
	serveStaticDir  string
	serveCORSOrigin string
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the SketchStack HTTP API server for the Web UI",
	RunE: func(cmd *cobra.Command, args []string) error {
		addr := fmt.Sprintf(":%d", servePort)
		handler := server.NewHandler(server.Options{
			CORSOrigin: serveCORSOrigin,
			StaticDir:  serveStaticDir,
		})
		fmt.Printf("SketchStack API server listening on http://localhost%s\n", addr)
		return http.ListenAndServe(addr, handler)
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
	serveCmd.Flags().IntVar(&servePort, "port", 8080, "Port to listen on")
	serveCmd.Flags().StringVar(&serveStaticDir, "static", "", "Optional directory of built Web UI static assets (e.g. ./web/dist)")
	serveCmd.Flags().StringVar(&serveCORSOrigin, "cors-origin", "*", "Allowed CORS origin")
}
