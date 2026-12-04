// swift-tools-version:5.9
import PackageDescription

let package = Package(
    name: "RudderTyperValidator",
    platforms: [
        .macOS(.v13),
        .iOS(.v13),
    ],
    dependencies: [
        .package(url: "https://github.com/rudderlabs/rudder-sdk-swift.git", exact: "1.2.1"),
    ],
    targets: [
        .target(
            name: "RudderTyper",
            dependencies: [
                .product(name: "RudderStackAnalytics", package: "rudder-sdk-swift"),
            ]
        ),
        // Generated from the multi-variant plan. A second module because its
        // top-level names (RudderTyperAnalytics, Property*) would collide with
        // the reference plan's if both lived in RudderTyper.
        .target(
            name: "MultiVariantTyper",
            dependencies: [
                .product(name: "RudderStackAnalytics", package: "rudder-sdk-swift"),
            ]
        ),
        .testTarget(
            name: "RudderTyperTests",
            dependencies: [
                "RudderTyper",
                "MultiVariantTyper",
                .product(name: "RudderStackAnalytics", package: "rudder-sdk-swift"),
            ]
        ),
    ]
)
