import { RudderAnalytics } from "@rudderstack/analytics-js/bundled";
import { beforeEach, describe, expect, it } from "vitest";
import { RudderTyper as MultiVariant } from "../RudderTyper/MultiVariant.ts";
import {
  TEST_CONFIG_BE_URL,
  TEST_DATA_PLANE_URL,
  TEST_WRITE_KEY,
  interceptor,
} from "./eventInterceptor.ts";

// An event with several variants takes one case from each variant at once. The
// `@ts-expect-error` lines are the compile-fail half of the contract: `npm run
// typecheck` fails when one of them stops being an error.
describe("RudderTyper.track — events with several variants", () => {
  let typer: MultiVariant;

  beforeEach(async () => {
    const analytics = new RudderAnalytics();
    analytics.load(TEST_WRITE_KEY, TEST_DATA_PLANE_URL, {
      configUrl: TEST_CONFIG_BE_URL,
      logLevel: "ERROR",
      queueOptions: { maxItems: 100, batch: { enabled: false } },
      sessions: { autoTrack: false },
      uaChTrackLevel: "none",
    });
    await new Promise<void>((resolve) => analytics.ready(() => resolve()));
    typer = new MultiVariant(() => analytics);
  });

  const euWeb = { region: "eu", vatId: "DE123", channel: "web", referrer: "ad" } as const;

  it("dispatches one case from each variant plus the base properties", async () => {
    typer.trackCheckoutStarted({
      userId: "u1",
      deviceType: "mobile",
      osVersion: "18.2",
      planTier: "pro",
      seats: 5,
      checkoutContext: euWeb,
    });

    const [event] = await interceptor.waitForEvents(1);

    expect(event.event).toBe("Checkout Started");
    expect(event.properties).toEqual({
      user_id: "u1",
      device_type: "mobile",
      os_version: "18.2",
      plan_tier: "pro",
      seats: 5,
      checkout_context: { region: "eu", vat_id: "DE123", channel: "web", referrer: "ad" },
    });
  });

  it("combines a different case from each variant", async () => {
    typer.trackCheckoutStarted({
      userId: "u2",
      deviceType: "desktop",
      monitorCount: 2,
      planTier: "free",
      checkoutContext: { region: "us", usState: "CA", channel: "app", appVersion: "4.1" },
    });

    const [event] = await interceptor.waitForEvents(1);

    expect(event.properties).toEqual({
      user_id: "u2",
      device_type: "desktop",
      monitor_count: 2,
      plan_tier: "free",
      checkout_context: { region: "us", us_state: "CA", channel: "app", app_version: "4.1" },
    });
  });

  it("accepts the default case of one variant while the other takes a named case", async () => {
    typer.trackCheckoutStarted({
      userId: "u3",
      deviceType: "tablet",
      planTier: "enterprise",
      trialDays: 14,
      checkoutContext: { region: "apac", channel: "web" },
    });

    const [event] = await interceptor.waitForEvents(1);

    expect(event.properties).toEqual({
      user_id: "u3",
      device_type: "tablet",
      plan_tier: "enterprise",
      trial_days: 14,
      checkout_context: { region: "apac", channel: "web" },
    });
  });

  it("dispatches an event whose properties are only variants", async () => {
    typer.trackSubscriptionChanged({ deviceType: "mobile", osVersion: "17", planTier: "free" });

    const [event] = await interceptor.waitForEvents(1);

    expect(event.event).toBe("Subscription Changed");
    expect(event.properties).toEqual({
      device_type: "mobile",
      os_version: "17",
      plan_tier: "free",
    });
  });

  // Both variants of "Device Registered" list osVersion. The caller sets it once;
  // the event type is the intersection of one case from each variant, so the
  // property is required when either selected case requires it.
  it("takes a property shared by two variants once", async () => {
    typer.trackDeviceRegistered({
      userId: "u4",
      deviceType: "mobile",
      osVersion: "18.2",
      planTier: "pro",
      seats: 5,
    });

    const [event] = await interceptor.waitForEvents(1);

    expect(event.event).toBe("Device Registered");
    expect(event.properties).toEqual({
      user_id: "u4",
      device_type: "mobile",
      os_version: "18.2",
      plan_tier: "pro",
      seats: 5,
    });
  });

  it("leaves a shared property out when no selected case requires it", async () => {
    typer.trackDeviceRegistered({ userId: "u5", deviceType: "desktop", planTier: "pro", seats: 1 });

    const [event] = await interceptor.waitForEvents(1);

    expect(event.properties).toEqual({
      user_id: "u5",
      device_type: "desktop",
      plan_tier: "pro",
      seats: 1,
    });
  });

  it("rejects a missing shared property when either selected case requires it", () => {
    const compileOnly = () => {
      // The mobile case requires osVersion; the pro case only lists it.
      // @ts-expect-error osVersion is required by the mobile case
      typer.trackDeviceRegistered({ userId: "u", deviceType: "mobile", planTier: "pro", seats: 1 });
      // The pro case lists osVersion as optional, but the plan default requires it.
      // @ts-expect-error osVersion is required by the plan default case
      typer.trackDeviceRegistered({ userId: "u", deviceType: "desktop", planTier: "enterprise" });
      // Given once, it satisfies both.
      typer.trackDeviceRegistered({ userId: "u", deviceType: "mobile", osVersion: "1", planTier: "enterprise" });
      // A wrong type for the shared property fails in both variants at once.
      // @ts-expect-error osVersion is a string
      typer.trackDeviceRegistered({ userId: "u", deviceType: "mobile", osVersion: 1, planTier: "free" });
    };
    expect(compileOnly).toBeTypeOf("function");
  });

  it("rejects mismatched cases and missing fields at compile time", () => {
    const compileOnly = () => {
      // A field of the desktop case on the mobile case.
      typer.trackCheckoutStarted({
        userId: "u",
        deviceType: "mobile",
        osVersion: "1",
        // @ts-expect-error monitorCount belongs to the desktop case
        monitorCount: 2,
        planTier: "free",
        checkoutContext: euWeb,
      });
      // The mobile case without its required osVersion.
      // @ts-expect-error osVersion is required for mobile
      typer.trackCheckoutStarted({ userId: "u", deviceType: "mobile", planTier: "free", checkoutContext: euWeb });
      // The pro case without its required seats.
      // @ts-expect-error seats is required for pro
      typer.trackCheckoutStarted({ userId: "u", deviceType: "desktop", planTier: "pro", checkoutContext: euWeb });
      // A field of the pro case on the free case.
      typer.trackCheckoutStarted({
        userId: "u",
        deviceType: "desktop",
        planTier: "free",
        // @ts-expect-error seats belongs to the pro case
        seats: 3,
        checkoutContext: euWeb,
      });
      // A discriminator value outside the enum.
      typer.trackCheckoutStarted({
        userId: "u",
        // @ts-expect-error "watch" is not a device type
        deviceType: "watch",
        planTier: "free",
        checkoutContext: euWeb,
      });
      // Nested custom type with two variants: the app channel needs appVersion.
      typer.trackCheckoutStarted({
        userId: "u",
        deviceType: "desktop",
        planTier: "free",
        // @ts-expect-error appVersion is required for the app channel
        checkoutContext: { region: "eu", vatId: "v", channel: "app" },
      });
      // A base property is still required.
      // @ts-expect-error userId is required
      typer.trackCheckoutStarted({ deviceType: "desktop", planTier: "free", checkoutContext: euWeb });
    };
    expect(compileOnly).toBeTypeOf("function");
  });
});
