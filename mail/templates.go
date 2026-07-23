package mail

const baseLayout = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <style>
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; line-height: 1.6; color: #333333; max-width: 600px; margin: 0 auto; background-color: #f5f5f5; }
        .container { background-color: #ffffff; border-radius: 8px; box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1); overflow: hidden; margin: 20px auto; }
        .header { background-color: #f8f9fa; padding: 25px 20px; text-align: center; border-bottom: 1px solid #eaeaea; }
        .header h2 { margin: 0; font-weight: 600; font-size: 24px; }
        .content { padding: 30px 25px; }
        .button { background-color: #4CAF50; color: white !important; padding: 12px 28px; text-decoration: none; border-radius: 4px; font-weight: 600; display: inline-block; margin: 20px 0; text-align: center; }
        .important-note { background-color: #fff8e1; border-left: 4px solid #ffc107; padding: 15px; margin: 20px 0; font-size: 0.95em; border-radius: 0 4px 4px 0; }
        .contact-info { margin-top: 25px; padding: 15px; background-color: #f1f3f9; border-radius: 6px; }
        .footer { margin-top: 30px; padding: 20px; background-color: #f8f9fa; font-size: 0.9em; color: #666666; text-align: center; border-top: 1px solid #eaeaea; }
        a { color: #4CAF50; text-decoration: none; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header"><h2>{{block "title" .}}API Manager{{end}}</h2></div>
        <div class="content">
            <p>Hello {{.Name}},</p>
            {{block "body" .}}{{end}}
            <div class="contact-info">
                <p><strong>Need help?</strong> Contact our support team:<br>
                Email: <a href="mailto:projects@subcode.africa">projects@subcode.africa</a><br>
                Phone: +255 654 051 622</p>
            </div>
            <p>Best regards,<br>The API Manager Team</p>
        </div>
        <div class="footer">
            <p><a href="{{.Url}}">{{.Url}}</a></p>
            <p>© 2025 API Manager. All rights reserved.</p>
        </div>
    </div>
</body>
</html>`

const welcome_template = `{{define "title"}}Welcome to API Manager{{end}}
{{define "body"}}
<p>Thank you for choosing API Manager. Please activate your account:</p>
<div style="text-align: center;"><a href="{{.Url}}/activate-account?token={{.Token}}" class="button">Activate Account</a></div>
<div class="important-note">Link expires in 3 days.</div>
{{end}}`

const activate_template = `{{define "title"}}Account Activation Required{{end}}
{{define "body"}}
<p>Your account requires activation to continue. Please click the button below:</p>
<div style="text-align: center;"><a href="{{.Url}}/activate-account?token={{.Token}}" class="button">Activate Account</a></div>
{{end}}`

const pwdreset_template = `{{define "title"}}Password Reset Request{{end}}
{{define "body"}}
<p>We received a request to reset your password. If this wasn't you, ignore this email.</p>
<div style="text-align: center;"><a href="{{.Url}}/reset-password?token={{.Token}}" class="button">Reset Password</a></div>
<div class="important-note">Link expires in 45 minutes.</div>
{{end}}`

const completedreset_template = `{{define "title"}}Password Changed{{end}}
{{define "body"}}
<div style="text-align: center;"><span style="font-size: 48px; color: #4CAF50;">✓</span><h3>Success!</h3></div>
<p>Your password has been successfully changed.</p>
{{end}}`