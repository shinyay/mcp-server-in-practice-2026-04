package com.example.mcpworkshop;

import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.security.config.annotation.web.builders.HttpSecurity;
import org.springframework.security.config.annotation.web.configuration.EnableWebSecurity;
import org.springframework.security.web.SecurityFilterChain;

@Configuration
@EnableWebSecurity
public class SecurityConfig {

    // TODO: Configure OAuth 2.1 resource server security
    // Requirements:
    // 1. Enable JWT-based OAuth2 resource server
    // 2. Allow unauthenticated access to /.well-known/** endpoints
    // 3. Require authentication for /mcp/** endpoints
    // 4. Configure JWT authentication converter for Azure Entra ID
    
    @Bean
    public SecurityFilterChain filterChain(HttpSecurity http) throws Exception {
        // TODO: Implement security configuration
        // Hints:
        // - http.oauth2ResourceServer(oauth2 -> oauth2.jwt(Customizer.withDefaults()))
        // - http.authorizeHttpRequests(auth -> auth
        //       .requestMatchers("/.well-known/**").permitAll()
        //       .requestMatchers("/mcp/**").authenticated()
        //   )
        
        return http.build();
    }
}
