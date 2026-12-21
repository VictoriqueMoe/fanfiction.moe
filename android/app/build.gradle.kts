import com.android.build.api.variant.GeneratesApkBuilder

plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.google.services)
    alias(libs.plugins.hilt)
    alias(libs.plugins.kotlin.compose)
    alias(libs.plugins.kotlin.serialization)
    alias(libs.plugins.ksp)
    alias(libs.plugins.room)
}

val keystoreFile = providers.environmentVariable("ANDROID_KEYSTORE_FILE")

android {
    namespace = "moe.fanfiction.app"
    compileSdk {
        version = release(37) {
            minorApiLevel = 1
        }
    }

    defaultConfig {
        applicationId = "moe.fanfiction.app"
        minSdk = 26
        targetSdk = 37
        versionCode = 2
        versionName = "1.0.0"
    }

    signingConfigs {
        if (keystoreFile.isPresent) {
            create("release") {
                storeFile = file(keystoreFile.get())
                storePassword = providers.environmentVariable("ANDROID_KEYSTORE_PASSWORD").get()
                keyAlias = providers.environmentVariable("ANDROID_KEY_ALIAS").get()
                keyPassword = providers.environmentVariable("ANDROID_KEYSTORE_PASSWORD").get()
            }
        }
    }

    buildTypes {
        debug {
            buildConfigField("String", "BASE_URL", "\"http://localhost:4330\"")
            buildConfigField("String", "SITE_ORIGIN", "\"http://localhost:5180\"")
            buildConfigField("String", "PAGES_URL", "\"http://10.0.2.2:5180\"")
            manifestPlaceholders["siteScheme"] = "http"
            manifestPlaceholders["siteHost"] = "10.0.2.2"
        }
        release {
            buildConfigField("String", "BASE_URL", "\"https://fanfiction.moe\"")
            buildConfigField("String", "SITE_ORIGIN", "\"https://fanfiction.moe\"")
            buildConfigField("String", "PAGES_URL", "\"https://fanfiction.moe\"")
            manifestPlaceholders["siteScheme"] = "https"
            manifestPlaceholders["siteHost"] = "fanfiction.moe"
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"))
            signingConfig = signingConfigs.findByName("release")
        }
    }

    buildFeatures {
        compose = true
        buildConfig = true
    }

    testOptions {
        unitTests.isReturnDefaultValues = true
    }

    bundle {
        language {
            enableSplit = false
        }
    }

    lint {
        warningsAsErrors = true
        disable += listOf("AndroidGradlePluginVersion", "GradleDependency", "NewerVersionAvailable")
    }
}

room3 {
    schemaDirectory("$projectDir/schemas")
}

androidComponents {
    beforeVariants(selector().withBuildType("debug")) { variant: GeneratesApkBuilder ->
        variant.targetSdk = 36
    }
}

dependencies {
    implementation(platform(libs.androidx.compose.bom))
    implementation(libs.androidx.activity.compose)
    implementation(libs.androidx.browser)
    implementation(libs.androidx.compose.material3)
    implementation(libs.androidx.compose.ui)
    implementation(libs.androidx.core)
    implementation(libs.androidx.hilt.viewmodel)
    implementation(libs.androidx.lifecycle.compose)
    implementation(libs.androidx.lifecycle.process)
    implementation(libs.androidx.navigation)
    implementation(libs.androidx.room.runtime)
    implementation(libs.androidx.work)
    implementation(libs.coil.compose)
    implementation(libs.coil.gif)
    implementation(libs.coil.okhttp)
    implementation(libs.commonmark)
    implementation(libs.commonmark.autolink)
    implementation(libs.commonmark.strikethrough)
    implementation(libs.commonmark.tables)
    implementation(libs.coroutines.android)
    implementation(libs.coroutines.play.services)
    implementation(libs.firebase.messaging)
    implementation(libs.hilt.android)
    implementation(libs.jsoup)
    implementation(libs.okhttp)
    implementation(libs.retrofit)
    implementation(libs.zxing.core)
    implementation(libs.retrofit.serialization)
    implementation(libs.serialization.json)
    ksp(libs.androidx.room.compiler)
    ksp(libs.hilt.compiler)
    ksp(libs.kotlin.metadata)
    annotationProcessor(libs.kotlin.metadata)

    testImplementation(libs.coroutines.test)
    testImplementation(libs.junit)
    testImplementation(libs.mockk)
}
