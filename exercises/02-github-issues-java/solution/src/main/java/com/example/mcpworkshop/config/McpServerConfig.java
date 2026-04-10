package com.example.mcpworkshop.config;

import com.example.mcpworkshop.prompts.IssueTriagePromptProvider;
import com.example.mcpworkshop.resources.GitHubResourceProvider;
import com.example.mcpworkshop.tools.GitHubIssuesTool;
import org.springframework.ai.tool.ToolCallbackProvider;
import org.springframework.ai.tool.method.MethodToolCallbackProvider;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;

/**
 * Configuration to register all @Tool-annotated beans with the MCP server.
 */
@Configuration
public class McpServerConfig {

    @Bean
    public ToolCallbackProvider toolCallbackProvider(
            GitHubIssuesTool issuesTool,
            GitHubResourceProvider resourceProvider,
            IssueTriagePromptProvider promptProvider) {
        return MethodToolCallbackProvider.builder()
                .toolObjects(issuesTool, resourceProvider, promptProvider)
                .build();
    }
}
