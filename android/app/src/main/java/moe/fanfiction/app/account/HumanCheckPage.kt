package moe.fanfiction.app.account

import kotlinx.serialization.json.Json

private fun scriptText(value: String): String = Json.encodeToString(value).replace("<", "\\u003c")

fun humanCheckPage(siteKey: String, theme: String): String = """
    <!doctype html>
    <html lang="en">
    <head>
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <style>body { margin: 0; display: flex; justify-content: center; background: transparent; }</style>
    </head>
    <body>
    <div id="check"></div>
    <script>
    function showCheck() {
        turnstile.render("#check", {
            sitekey: ${scriptText(siteKey)},
            theme: ${scriptText(theme)},
            callback: function (token) { HumanCheck.token(token); },
            "expired-callback": function () { HumanCheck.token(""); },
            "error-callback": function () { HumanCheck.failed(); }
        });
    }
    </script>
    <script src="https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit&onload=showCheck" onerror="HumanCheck.failed()"></script>
    </body>
    </html>
""".trimIndent()
