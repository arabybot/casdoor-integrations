Casdoor's verification codes on WhatsApp instead of SMS, through [ArabyBot](https://arabybot.com) and the official WhatsApp Business API.

**Install**

1. Download `bundle.json` and `arabybot.wasm`.
2. On the **Marketplace** page of the Casdoor console (4.28 or newer), upload both files together.
3. Leave the client ID empty and enter your ArabyBot send key as the client secret.
4. On the provider's page, set **Template code** to the name of your approved WhatsApp template, such as `login_code` or `login_code:ar`, and send a test message.

[The set-up page](https://arabybot.com/integrations/casdoor?lang=en) has every step in English, Arabic and French.

The module is built and tested by this repository's workflow: it is run in Casdoor's own runtime against a stand-in for the API, then installed in a real Casdoor. It can only reach `app.arabybot.com`. The source is in [`integrations/action/arabybot`](https://github.com/arabybot/casdoor-integrations/tree/arabybot-whatsapp/integrations/action/arabybot), under the Apache 2.0 licence.
