// Package jetemail provides a Go client for the JetEmail transactional email API.
//
// Create a client with your API key and use it to send emails:
//
//	client := jetemail.NewClient("your-api-key")
//
//	resp, err := client.Emails.Send(&jetemail.SendEmailRequest{
//		From:    "You <you@yourdomain.com>",
//		To:      []string{"recipient@example.com"},
//		Subject: "Hello",
//		Html:    "<p>Hello!</p>",
//	})
//
// For batch sending (up to 100 emails per request):
//
//	resp, err := client.Batch.Send(emails)
//
// For webhook signature verification:
//
//	err := jetemail.VerifyWebhook(jetemail.VerifyWebhookParams{
//		Signature: r.Header.Get("X-Webhook-Signature"),
//		Timestamp: r.Header.Get("X-Webhook-Timestamp"),
//		Body:      body,
//		Secret:    "your-webhook-secret",
//	})
package jetemail
