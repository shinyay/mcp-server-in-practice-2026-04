package com.example.mcpworkshop.observability;

import io.micrometer.core.instrument.Counter;
import io.micrometer.core.instrument.MeterRegistry;
import io.micrometer.core.instrument.Timer;
import org.aspectj.lang.ProceedingJoinPoint;
import org.aspectj.lang.annotation.Around;
import org.aspectj.lang.annotation.Aspect;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Component;

/**
 * Spring AOP aspect that automatically instruments every {@code @Tool}-annotated
 * method with Micrometer metrics and structured logging.
 *
 * <p>Captured telemetry:
 * <ul>
 *   <li><b>mcp.tool.calls</b> – counter with {@code tool} and {@code status} tags</li>
 *   <li><b>mcp.tool.duration</b> – timer with {@code tool} tag (includes p50/p95/p99)</li>
 * </ul>
 *
 * <p>Usage: register this bean in your Spring context (component-scan picks it up
 * automatically) and ensure {@code spring-boot-starter-aop} is on the classpath.
 */
@Aspect
@Component
public class ToolMetricsAspect {

    private static final Logger log = LoggerFactory.getLogger(ToolMetricsAspect.class);

    private final MeterRegistry meterRegistry;

    public ToolMetricsAspect(MeterRegistry meterRegistry) {
        this.meterRegistry = meterRegistry;
    }

    /**
     * Intercepts any method annotated with {@code @Tool} from the Spring AI
     * tool annotation package and records call count, latency, and errors.
     */
    @Around("@annotation(org.springframework.ai.tool.annotation.Tool)")
    public Object measureToolCall(ProceedingJoinPoint joinPoint) throws Throwable {
        String toolName = joinPoint.getSignature().getName();
        Timer.Sample sample = Timer.start(meterRegistry);

        try {
            Object result = joinPoint.proceed();

            // Record successful invocation
            Counter.builder("mcp.tool.calls")
                    .tag("tool", toolName)
                    .tag("status", "success")
                    .register(meterRegistry)
                    .increment();

            log.info("Tool call succeeded: {}", toolName);
            return result;

        } catch (Throwable t) {
            // Record failed invocation
            Counter.builder("mcp.tool.calls")
                    .tag("tool", toolName)
                    .tag("status", "error")
                    .register(meterRegistry)
                    .increment();

            log.error("Tool call failed: {}: {}", toolName, t.getMessage());
            throw t;

        } finally {
            // Always record the duration, regardless of outcome
            sample.stop(
                    Timer.builder("mcp.tool.duration")
                            .tag("tool", toolName)
                            .register(meterRegistry));
        }
    }
}
