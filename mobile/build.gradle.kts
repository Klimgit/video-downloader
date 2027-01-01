import java.net.URI
import java.security.MessageDigest

plugins {
    kotlin("multiplatform") version "2.2.21"
    kotlin("plugin.compose") version "2.2.21"
    id("org.jetbrains.compose") version "1.8.2"
    id("com.android.application") version "8.10.1"
}

kotlin {
    androidTarget()
    iosArm64()
    iosSimulatorArm64()

    sourceSets {
        commonMain.dependencies {
            implementation(compose.material3)
            implementation("org.jetbrains.kotlinx:kotlinx-coroutines-core:1.10.2")
        }
        commonTest.dependencies { implementation(kotlin("test")) }
        androidUnitTest.dependencies { implementation("org.jetbrains.kotlinx:kotlinx-coroutines-test:1.10.2") }
        androidMain.dependencies {
            implementation("androidx.activity:activity-compose:1.9.3")
            implementation("androidx.lifecycle:lifecycle-viewmodel-ktx:2.8.7")
            implementation("androidx.lifecycle:lifecycle-runtime-compose:2.8.7")
            implementation("io.github.junkfood02.youtubedl-android:library:0.18.1")
            implementation("io.github.junkfood02.youtubedl-android:ffmpeg:0.18.1")
        }
    }
}

android {
    namespace = "dev.klimgit.vdl"
    compileSdk = 35
    defaultConfig {
        minSdk = 29
        targetSdk = 35
        versionCode = providers.gradleProperty("vdlVersionCode").orNull?.toInt() ?: 1
        versionName = providers.gradleProperty("vdlVersion").getOrElse("0.0.0-dev")
    }
    splits.abi {
        isEnable = true
        reset()
        include("arm64-v8a", "x86_64")
    }
    packaging.jniLibs.useLegacyPackaging = true
    packaging.dex.useLegacyPackaging = true
}

val engineVersion = "2026.12.12"
val engineResources = layout.buildDirectory.dir("generated/engine/res")
val bundleEngine by tasks.registering {
    val output = engineResources.get().file("raw/ytdlp").asFile
    inputs.property("version", engineVersion)
    outputs.file(output)
    doLast {
        val url = URI("https://github.com/yt-dlp/yt-dlp/releases/download/$engineVersion/yt-dlp")
        val bytes = url.toURL().readBytes()
        val digest = MessageDigest.getInstance("SHA-256").digest(bytes).joinToString("") { "%02x".format(it) }
        check(digest == "64dc23fcd1838b1c085d20b4e60c63add7d8847f93348f58f28dc91ddf9a07cf")
        output.parentFile.mkdirs()
        output.writeBytes(bytes)
    }
}

android.sourceSets["main"].res.srcDir(engineResources)
tasks.named("preBuild") { dependsOn(bundleEngine) }
