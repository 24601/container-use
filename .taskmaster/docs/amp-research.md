Querying perplexity using sonar-pro for: Amp by Sourcegraph AI code assistant features capabilities MCP integration with maxTokens: 21000
**Amp by Sourcegraph** is a new AI coding assistant built to enhance developer productivity and provide enterprise-grade capabilities. It extends Sourcegraph’s core focus on code search and automation, introducing advanced agentic capabilities through seamless **MCP (Machine Context Provider) integration**.

### Key Features & Capabilities of Amp

- **AI-Powered Chat and Code Assistance:** Amp delivers AI chat, code generation, search, and prompt-based automation within a single interface, accessible from common developer tools and IDEs[1][3].
- **Enterprise-Ready Collaboration:** Emphasizes team productivity, ensuring *consistency* and *quality* by using shared prompts, codebase-wide context, and workflow integrations[1][3].
- **Integrated with Non-Code Tools:** Amp, like Cody, can ingest context from tools such as Notion, Linear, and Prometheus, enriching its understanding beyond just code[1].
- **Automated Context Gathering:** Through MCP integration, Amp’s agent can autonomously invoke tools to collect relevant project context and inject this information directly into responses, making its recommendations and actions more tailored and reliable[4].
- **Codebase-Wide Operations:** Automates large-scale changes (e.g., version bumps, vulnerability fixes) with its search and refactoring tools, helping teams manage and evolve complex codebases efficiently[3].
- **Security and Allowlisting via MCP:** 
  - Amp introduces a **dedicated MCP configuration panel** directly in the chat UI for straightforward set up[2].
  - Comes pre-bundled with useful MCP servers, such as built-in support for mermaid diagram generation in chat[2].
  - **Command allowlisting** enables admins to precisely define which CLI commands the agent is allowed to execute within a project, with settings stored in the repository[2]. This is a foundational security feature for enterprise usage, and while basic wildcarding is supported, further granularity is expected in future updates[2].

### MCP (Machine Context Provider) Integration

Amp’s **MCP integration** is central to its advanced context-awareness:
- **Automated Tool Use:** The agent can autonomously invoke MCP tools to gather supplemental project context, improving the quality of code generation, analysis, and refactorings[4].
- **Direct Context Injection:** Leveraged context from MCP tools is automatically incorporated into Amp’s responses, enhancing relevance and accuracy[4].
- **Flexible Configuration:** The MCP configuration panel allows for intuitive management, including specifying trusted tools/commands, security settings, and integration behaviors, all from within the chat UI[2].

### Unique Aspects

| Feature                         | Description                                                          |
|----------------------------------|----------------------------------------------------------------------|
| **Agentic Context Gathering**    | Autonomously gathers, filters, and injects project context using MCP[4]. |
| **Built-in Diagramming**         | Generates mermaid charts and visualizations inline via MCP servers[2].   |
| **Command Allowlisting**         | Restricts and configures CLI command use for the AI securely[2].        |
| **IDE and CLI Integration**      | Works directly in commonly used developer environments[3].             |
| **Enterprise-Grade Permissions** | Foundations for robust permission handling and security[2].             |

**Amp** represents a significant evolution for Sourcegraph’s AI tooling, bridging deep project understanding, robust automation, enterprise security, and configurability into a unified AI assistant with powerful MCP context-awareness[2][4].