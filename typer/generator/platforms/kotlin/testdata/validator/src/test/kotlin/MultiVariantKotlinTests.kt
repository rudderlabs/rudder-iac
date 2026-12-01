package com.rudderstack.ruddertyper.multivariant

import com.rudderstack.ruddertyper.EventValidation
import com.rudderstack.ruddertyper.EventValidationPlugin
import com.rudderstack.sdk.kotlin.core.Analytics
import com.rudderstack.sdk.kotlin.core.Configuration
import com.rudderstack.sdk.kotlin.core.internals.policies.CountFlushPolicy
import kotlinx.serialization.json.*
import org.junit.jupiter.api.BeforeEach
import org.junit.jupiter.api.Test

// An event with several variants takes one case from each variant. The compile-fail
// half of the contract (a field of the wrong case, a missing required field) cannot
// run under JUnit; the generator tests and the DEX-1185 compile evidence cover it.
class MultiVariantKotlinTests {
    private lateinit var analytics: Analytics
    private lateinit var validations: EventValidationPlugin
    private lateinit var typer: RudderAnalytics

    @BeforeEach
    fun setup() {
        val config = Configuration(
            writeKey = "test-write-key",
            controlPlaneUrl = "https://localhost:1234",
            dataPlaneUrl = "https://localhost:1234",
            flushPolicies = listOf(CountFlushPolicy(1))
        )
        analytics = Analytics(config)
        validations = EventValidationPlugin()
        analytics.add(validations)
        typer = RudderAnalytics(analytics)
    }

    @Test
    fun testTrackCheckoutStartedMergesOneCaseFromEachVariant() {
        typer.trackCheckoutStarted(
            properties = TrackCheckoutStartedProperties(
                checkoutContext = CustomTypeCheckoutContext(
                    region = CustomTypeCheckoutContextRegion.CaseEu(vatId = "DE123"),
                    channel = CustomTypeCheckoutContextChannel.CaseWeb(referrer = "ad")
                ),
                userId = "u1",
                deviceType = TrackCheckoutStartedPropertiesDeviceType.CaseMobile(osVersion = "18.2"),
                planTier = TrackCheckoutStartedPropertiesPlanTier.CasePro(seats = 5)
            )
        )

        analytics.flush()
        validations.validateCount(1)
        validations.validateNext(EventValidation.TrackValidation(
            name = "Checkout Started",
            properties = buildJsonObject {
                put("checkout_context", buildJsonObject {
                    put("region", "eu")
                    put("vat_id", "DE123")
                    put("channel", "web")
                    put("referrer", "ad")
                })
                put("user_id", "u1")
                put("os_version", "18.2")
                put("device_type", "mobile")
                put("seats", 5)
                put("plan_tier", "pro")
            }
        ))
    }

    @Test
    fun testTrackCheckoutStartedDefaultCaseKeepsItsDiscriminator() {
        typer.trackCheckoutStarted(
            properties = TrackCheckoutStartedProperties(
                checkoutContext = CustomTypeCheckoutContext(
                    region = CustomTypeCheckoutContextRegion.Default(region = PropertyRegion.APAC),
                    channel = CustomTypeCheckoutContextChannel.CaseApp(appVersion = "4.1")
                ),
                userId = "u2",
                deviceType = TrackCheckoutStartedPropertiesDeviceType.Default(deviceType = PropertyDeviceType.TABLET),
                planTier = TrackCheckoutStartedPropertiesPlanTier.Default(
                    planTier = PropertyPlanTier.ENTERPRISE,
                    trialDays = 14
                )
            )
        )

        analytics.flush()
        validations.validateCount(1)
        validations.validateNext(EventValidation.TrackValidation(
            name = "Checkout Started",
            properties = buildJsonObject {
                put("checkout_context", buildJsonObject {
                    put("region", "apac")
                    put("app_version", "4.1")
                    put("channel", "app")
                })
                put("user_id", "u2")
                put("device_type", "tablet")
                put("trial_days", 14)
                put("plan_tier", "enterprise")
            }
        ))
    }

    @Test
    fun testTrackSubscriptionChangedHasOnlyVariantProperties() {
        typer.trackSubscriptionChanged(
            properties = TrackSubscriptionChangedProperties(
                deviceType = TrackSubscriptionChangedPropertiesDeviceType.CaseDesktop(monitorCount = 2),
                planTier = TrackSubscriptionChangedPropertiesPlanTier.CaseFree()
            )
        )

        analytics.flush()
        validations.validateCount(1)
        validations.validateNext(EventValidation.TrackValidation(
            name = "Subscription Changed",
            properties = buildJsonObject {
                put("monitor_count", 2)
                put("device_type", "desktop")
                put("plan_tier", "free")
            }
        ))
    }
}
