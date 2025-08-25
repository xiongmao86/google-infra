package main

import (
	// "context"
	// "os"
	"net/http"

	// "google.golang.org/protobuf/proto"

	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/analytics"
	// "go.chromium.org/luci/server/auth"
	// "go.chromium.org/luci/server/auth/openid"
	"go.chromium.org/luci/server/cron"
	"go.chromium.org/luci/server/encryptedcookies"
	"go.chromium.org/luci/server/gaeemulation"
	"go.chromium.org/luci/server/loginsessions"
	"go.chromium.org/luci/server/mailer"
	"go.chromium.org/luci/server/module"
	"go.chromium.org/luci/server/redisconn"
	"go.chromium.org/luci/server/router"
	"go.chromium.org/luci/server/secrets"
	// "go.chromium.org/luci/server/templates"
	"go.chromium.org/luci/server/tq"
)

// var logCfg = gologger.LoggerConfig{
// 	Format: `%{message}`,
// 	Out:    os.Stderr,
// }

func main() {
	// notify.InitDispatcher(&tq.Default)
	// ctx := logCfg.Use(context.Background())
	// body := "<p>Purely a test</p>"
	// byteSlice := []byte(body)
	// message := &proto.Message{
	// 	recipients:  "rgw@google.com",
	// 	subject: "testing",
	// 	body_gzip:   byteSlice,
	// }
	// notify.SendEmail(ctx, message)
	modules := []module.Module{
		analytics.NewModuleFromFlags(),
		cron.NewModuleFromFlags(),
		encryptedcookies.NewModuleFromFlags(),
		gaeemulation.NewModuleFromFlags(),
		loginsessions.NewModuleFromFlags(),
		mailer.NewModuleFromFlags(),
		redisconn.NewModuleFromFlags(),
		secrets.NewModuleFromFlags(),
		tq.NewModuleFromFlags(),
	}
	// email := "rgw@google.com"
	// template := "test"
	// recipient := notify.EmailNotify{
	// 	Email: email,
	// 	Template: template,
	// 	MatchingSteps: nil,
	// }

	// recipients := []notify.EmailNotify{recipient}
	server.Main(nil, modules, func(srv *server.Server) error {
		srv.Routes.GET("/send-mail", nil, func(c *router.Context) {
			err := mailer.Send(c.Request.Context(), &mailer.Mail{
				To:       []string{"rgw@google.com"},
				Subject:  "Hi",
				TextBody: "How are you doing?",
			})
			if err != nil {
				http.Error(c.Writer, err.Error(), 500)
			}
		})
		return nil
	})
}

// // EmailNotify contains information for delivery and personalization of notification emails.
// type EmailNotify struct {
// 	Email         string `json:"email"`
// 	Template      string `json:"template"`
// 	MatchingSteps []*buildbucketpb.Step
// }
