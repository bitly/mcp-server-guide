# **Bitly MCP Server Guide**

The Bitly MCP server lets AI assistants create and manage Bitly links and QR Codes, check performance, set up custom domains, and build landing pages, all from a conversation. It offers the same core capabilities as the Bitly website and API.

Server URL: [https://api-ssl.bitly.com/v4/mcp](https://api-ssl.bitly.com/v4/mcp)

Full documentation lives at [dev.bitly.com/bitly-mcp](https://dev.bitly.com/bitly-mcp/). Use of the server is subject to Bitly's [Terms of Service](https://bitly.com/pages/terms-of-service/) and [Privacy Policy](https://bitly.com/pages/privacy/).

## **What you can do**

* **Create and manage links.** Shorten URLs with custom back-halves, titles, tags, UTMs, and custom domains. Redirect links, archive, and edit up to 100 links at once.
* **Create and customize QR Codes.** Generate a QR Code for any URL or short link, and customize it with your colors, logo, pattern, or frame.
* **Understand performance.** Get clicks and scans by country, device, referrer, or over time, for your links, QR Codes, and landing pages.
* **Set up dynamic routing.** Send visitors to different destinations by country, region, device, or OS, and set a link or QR Code to stop working on a date you choose.
* **Manage custom domains.** Connect a domain you own, register your complimentary domain, or check DNS status.
* **Build landing pages.** Create, edit, template, and publish Bitly Pages and their content blocks, including link-in-bios and digital business cards.
* **Work in bulk.** Upload CSV or XLSX files to create links, and export link and QR Code data as CSV.
* **Check your account.** Review your organizations, groups, default domains, and plan limits and usage.

## **Before you begin**

* You need a Bitly account.
* Choose how to authenticate. OAuth 2.1 is recommended for clients that support it. Bitly supports Dynamic Client Registration, so the client registers itself, and tokens refresh automatically. The OAuth scope is `mcp.all`.
* If your client does not support OAuth, use an API token. Generate one at [bitly.com/settings/api](https://bitly.com/settings/api) and send it as a Bearer token.
* Some actions need admin rights. Organization admins can connect, register, and change domains. Group admins can rename a group and change its default domain.
* Treat your API token like a password. Never commit it to a repository.

## **Connect to the Bitly MCP server**

Pick your client below. For clients that use a JSON file, restart the client after you save the change.

### **Claude (claude.ai)**

1. Open your workspace settings and go to MCP servers.
2. Add the server URL and set authentication to OAuth.
3. Log in to Bitly and authorize.

On Team and Enterprise plans, a Workspace Admin must enable this first.

### **Claude Desktop**

Edit `claude_desktop_config.json`. On macOS it is at `~/Library/Application Support/Claude/claude_desktop_config.json`. On Windows it is at `%APPDATA%\Claude\claude_desktop_config.json`.

With OAuth, add the server URL:

```json
{
  "mcpServers": {
    "Bitly": {
      "url": "https://api-ssl.bitly.com/v4/mcp"
    }
  }
}
```

With an API token, use the `mcp-remote` proxy. This requires Node.js 20 LTS or higher.

```json
{
  "mcpServers": {
    "Bitly": {
      "command": "npx",
      "args": [
        "mcp-remote",
        "https://api-ssl.bitly.com/v4/mcp",
        "--header",
        "Authorization: Bearer ${AUTH_TOKEN}"
      ],
      "env": {
        "AUTH_TOKEN": "YOUR_BITLY_AUTH_TOKEN"
      }
    }
  }
}
```

### **Claude Code**

Add the server to `~/.claude/mcp.json`, then restart Claude Code.

```json
{
  "mcpServers": {
    "Bitly": {
      "type": "http",
      "url": "https://api-ssl.bitly.com/v4/mcp"
    }
  }
}
```

To use an API token instead of OAuth, add a header:

```json
{
  "mcpServers": {
    "Bitly": {
      "type": "http",
      "url": "https://api-ssl.bitly.com/v4/mcp",
      "headers": {
        "Authorization": "Bearer YOUR_BITLY_AUTH_TOKEN"
      }
    }
  }
}
```

### **Cursor**

Add the same configuration as Claude Code to `~/.cursor/mcp.json`, then restart Cursor. OAuth and API token setups both work.

### **VS Code**

Add the server to `~/.vscode/mcp.json`. VS Code uses a `servers` key instead of `mcpServers`.

```json
{
  "servers": {
    "Bitly": {
      "type": "http",
      "url": "https://api-ssl.bitly.com/v4/mcp"
    }
  }
}
```

For an API token, add the same `headers` block shown for Claude Code.

### **Windsurf**

Windsurf connects through the `mcp-remote` proxy with an API token. Add the same `command`, `args`, and `env` block shown for Claude Desktop to `~/.windsurf/config.json`. This requires Node.js 20 LTS or higher.

### **ChatGPT**

1. Go to Settings, then Apps & Connectors, then Advanced Settings, and turn on Developer Mode.
2. Click Create and enter the server URL.
3. Set authentication to OAuth, then log in to Bitly and authorize.

This requires a Plus, Team, Enterprise, or Edu plan. On workspace plans, you must be an admin to open these settings.

### **Other clients**

Any client that supports HTTP transport can use the universal configuration:

```json
{
  "mcpServers": {
    "Bitly": {
      "type": "http",
      "url": "https://api-ssl.bitly.com/v4/mcp",
      "headers": {
        "Authorization": "Bearer YOUR_BITLY_AUTH_TOKEN"
      }
    }
  }
}
```

For clients that only support stdio, use the `mcp-remote` configuration shown for Claude Desktop. See [Configuration Details](https://dev.bitly.com/bitly-mcp/using-the-bitly-mcp-server/configuration-details/) for more, including Perplexity and Microsoft 365 Copilot.

## **Verify your connection**

Ask your assistant: "What Bitly tools are available?" You should see a list of Bitly tools. Then try a first task:

```
Please shorten this URL: https://example.com/very-long-url
```

Open Bitly and confirm the new link appears in your account.

## **Example prompts**

Describe the outcome you want, not the tool name. The more context you give, the better the result.

* "Create a short link for our spring sale page on my custom domain with a custom back-half, title it 'Spring Sale', and tag it 'spring-campaign'."
* "Show me how all my 'spring-campaign' links are performing, including top countries, channels, and devices."
* "Archive all links tagged 'test' that have fewer than 5 clicks."
* "Create a QR Code for our menu with my brand colors."
* "Create a Bitly Page for my link-in-bio, with buttons for our menu, online ordering, and social links."
* "Suggest available custom domains for my brand."

More examples are in [Usage Examples](https://dev.bitly.com/bitly-mcp/using-the-bitly-mcp-server/usage-examples/).

## **Skills**

The MCP server gives an assistant data and actions. Skills give it step-by-step guidance for completing a full workflow, so results are more consistent and you do less back and forth. This repository includes five skills, one folder each.

* **bitly-onboarding.** Introduces what Bitly MCP can do right after you connect, tailoring the walkthrough for new users or showing existing customers a quick account summary and recent performance.
* **bitly-links-and-codes-planning.** Plans branded links and QR Codes with clear naming and tracking, then creates and verifies the assets you approve.
* **bitly-performance-report.** Produces an executive-ready report in your reporting time zone, with trends, breakdowns, insights, and recommended actions.
* **bitly-account-snapshot.** Gives a read-only overview of your account: identity, plan, groups, domains, defaults, and existing assets.
* **bitly-link-cleanup.** Proposes exact changes to organize your existing links, then applies and verifies them after you confirm.

## **Tools**

The server provides tools in these areas. See the [MCP Tools Reference](https://dev.bitly.com/bitly-mcp/using-the-bitly-mcp-server/mcp-tools-reference/) for every tool, its inputs, and its constraints.

* **Links:** create, read, update, delete, and bulk-edit short links.
* **QR Codes:** create, read, update, and list QR Codes, and retrieve the image.
* **Analytics:** link, group, QR Code, and Bitly Page performance.
* **Custom domains:** validate, connect, verify, register, and configure domains.
* **Bitly Pages:** create, edit, template, and publish landing pages and add content to the page.
* **Bulk uploads and export:** upload files and export data as CSV.
* **Account, organizations, and groups:** profile, groups, default domains, and plan limits.

Every tool accepts a `response_format` parameter. It defaults to `text`, and `json` returns the underlying API response.

## **Limits and behavior to know**

* Dynamic routing allows up to 10 rules per link or QR Code.
* Bulk link updates handle up to 100 links per request. One invalid link fails the whole request, and changes apply asynchronously.
* You can delete a short link only if it has not been edited.
* Deleting a Bitly Page takes the live version down.
* Domain DNS verification is asynchronous and can take 24 to 48 hours. Each organization has one pending custom domain slot.
* Registering a complimentary domain cannot be undone and uses your allowance.
* Features vary by plan. Detailed plan information can be found [here](https://bitly.com/pages/pricing/).

## **Troubleshooting**

* **Config file not found.** Confirm you are editing the right file for your platform. Create the directory if your client needs it.
* **JSON errors.** Validate the file and check for trailing commas.
* **The server will not connect.** Confirm your token is correct and has not expired, the JSON is valid, and your client supports the transport you chose. Restart the client after every change.

## **Changelog**

See the [MCP Changelog](https://dev.bitly.com/bitly-mcp/overview/mcp-changelog/) for recent changes.

## **Support**

Questions or problems? Contact [Bitly API support](https://bitly.is/API-support).

## **Brand and icon guidelines**

See the [Bitly Brand Usage Guidelines](https://brand.bitly.net/7c7f5d75d/p/39f76a-bitly) for how to use the Bitly name and logo.
