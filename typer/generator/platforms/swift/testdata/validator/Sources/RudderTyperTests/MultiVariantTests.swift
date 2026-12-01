import XCTest
import RudderStackAnalytics
import MultiVariantTyper

// An event with several variants takes one case from each variant. The
// compile-fail half of the contract (a field of the wrong case, a missing
// required field) cannot run under XCTest; it is covered by the generator
// tests and recorded in the DEX-1185 compile evidence.
final class MultiVariantTests: XCTestCase {
    var analytics: Analytics!
    var validations: EventValidationPlugin!
    var typer: RudderTyperAnalytics!

    override func setUp() {
        super.setUp()
        let config = Configuration(
            writeKey: "test-write-key",
            dataPlaneUrl: "https://localhost:1234",
            controlPlaneUrl: "https://localhost:1234",
            flushPolicies: [CountFlushPolicy(flushAt: 1)],
            trackApplicationLifecycleEvents: false,
            sessionConfiguration: SessionConfiguration(automaticSessionTracking: false)
        )
        analytics = Analytics(configuration: config)
        validations = EventValidationPlugin()
        analytics.add(plugin: validations)
        typer = RudderTyperAnalytics(analytics: analytics)
    }

    func testTrackCheckoutStartedMergesOneCaseFromEachVariant() {
        typer.trackCheckoutStarted(properties: TrackCheckoutStartedProperties(
            checkoutContext: CustomTypeCheckoutContext(
                region: .caseEu(.init(vatId: "DE123")),
                channel: .caseWeb(.init(referrer: "ad"))
            ),
            userId: "u1",
            deviceType: .caseMobile(.init(osVersion: "18.2")),
            planTier: .casePro(.init(seats: 5))
        ))
        analytics.flush()

        validations.validateCount(1)
        validations.validateNext(.track(name: "Checkout Started", properties: [
            "user_id": "u1",
            "device_type": "mobile",
            "os_version": "18.2",
            "plan_tier": "pro",
            "seats": 5,
            "checkout_context": [
                "region": "eu",
                "vat_id": "DE123",
                "channel": "web",
                "referrer": "ad",
            ],
        ]))
    }

    func testTrackCheckoutStartedDefaultCaseKeepsItsDiscriminator() {
        typer.trackCheckoutStarted(properties: TrackCheckoutStartedProperties(
            checkoutContext: CustomTypeCheckoutContext(
                region: .other(.init(region: .apac)),
                channel: .caseApp(.init(appVersion: "4.1"))
            ),
            userId: "u2",
            deviceType: .other(.init(deviceType: .tablet)),
            planTier: .other(.init(planTier: .enterprise, trialDays: 14))
        ))
        analytics.flush()

        validations.validateCount(1)
        validations.validateNext(.track(name: "Checkout Started", properties: [
            "user_id": "u2",
            "device_type": "tablet",
            "plan_tier": "enterprise",
            "trial_days": 14,
            "checkout_context": [
                "region": "apac",
                "channel": "app",
                "app_version": "4.1",
            ],
        ]))
    }

    func testTrackSubscriptionChangedHasOnlyVariantProperties() {
        typer.trackSubscriptionChanged(properties: TrackSubscriptionChangedProperties(
            deviceType: .caseDesktop(.init(monitorCount: 2)),
            planTier: .caseFree(.init())
        ))
        analytics.flush()

        validations.validateCount(1)
        validations.validateNext(.track(name: "Subscription Changed", properties: [
            "device_type": "desktop",
            "monitor_count": 2,
            "plan_tier": "free",
        ]))
    }

    // Both variants of "Device Registered" list os_version. Each variant keeps
    // its own field; the later variant (plan_tier) wins when both set the key,
    // and a nil never overwrites a value that is present.
    private func trackDeviceRegistered(deviceType: TrackDeviceRegisteredPropertiesDeviceType, planOs: PropertyOsVersion?) {
        typer.trackDeviceRegistered(properties: TrackDeviceRegisteredProperties(
            userId: "u1",
            deviceType: deviceType,
            planTier: .casePro(.init(seats: 5, osVersion: planOs))
        ))
        analytics.flush()
    }

    private func expectedDeviceRegistered(deviceType: String, osVersion: String) -> EventValidation {
        .track(name: "Device Registered", properties: [
            "user_id": "u1",
            "device_type": deviceType,
            "os_version": osVersion,
            "plan_tier": "pro",
            "seats": 5,
        ])
    }

    func testSharedPropertyWithSameValueIsSerializedOnce() {
        trackDeviceRegistered(deviceType: .caseMobile(.init(osVersion: "18.2")), planOs: "18.2")

        validations.validateCount(1)
        validations.validateNext(expectedDeviceRegistered(deviceType: "mobile", osVersion: "18.2"))
    }

    func testSharedPropertyTakesTheLaterVariantsValue() {
        trackDeviceRegistered(deviceType: .caseMobile(.init(osVersion: "17")), planOs: "18")

        validations.validateCount(1)
        validations.validateNext(expectedDeviceRegistered(deviceType: "mobile", osVersion: "18"))
    }

    func testSharedPropertyKeepsTheEarlierValueWhenTheLaterIsNil() {
        trackDeviceRegistered(deviceType: .caseMobile(.init(osVersion: "17")), planOs: nil)

        validations.validateCount(1)
        validations.validateNext(expectedDeviceRegistered(deviceType: "mobile", osVersion: "17"))
    }

    func testSharedPropertySetOnlyByTheOptionalVariant() {
        trackDeviceRegistered(deviceType: .caseDesktop(.init()), planOs: "16")

        validations.validateCount(1)
        validations.validateNext(expectedDeviceRegistered(deviceType: "desktop", osVersion: "16"))
    }
}
