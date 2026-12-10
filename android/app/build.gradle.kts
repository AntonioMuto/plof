plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.android)
    alias(libs.plugins.kotlin.compose)
    alias(libs.plugins.kotlin.serialization)
}

import java.util.Properties

val apiUrl = providers.gradleProperty("plof.apiUrl").getOrElse("http://10.0.2.2:8080")

// Firma della release: keystore.properties (fuori dal repository) oppure variabili d'ambiente.
// Senza, assembleRelease produce un APK non firmato.
val signing = Properties().apply {
    val f = rootProject.file("keystore.properties")
    if (f.exists()) f.inputStream().use(::load)
    System.getenv("PLOF_KEYSTORE")?.let { setProperty("storeFile", it) }
    System.getenv("PLOF_KEYSTORE_PASSWORD")?.let { setProperty("storePassword", it) }
    System.getenv("PLOF_KEY_ALIAS")?.let { setProperty("keyAlias", it) }
    System.getenv("PLOF_KEY_PASSWORD")?.let { setProperty("keyPassword", it) }
}
val canSign = listOf("storeFile", "storePassword", "keyAlias", "keyPassword").all { !signing.getProperty(it).isNullOrBlank() }

android {
    namespace = "app.plof.game"
    compileSdk = 36

    defaultConfig {
        applicationId = "app.plof.game"
        minSdk = 26
        targetSdk = 36
        versionCode = providers.gradleProperty("plof.versionCode").getOrElse("1").toInt()
        versionName = providers.gradleProperty("plof.versionName").getOrElse("0.1.0")
        buildConfigField("String", "API_URL", "\"$apiUrl\"")
        // HTTP in chiaro solo se il server è http:// (VPS senza dominio); con https:// mai
        manifestPlaceholders["networkConfig"] =
            if (apiUrl.startsWith("http://")) "@xml/network_security_config_http" else "@xml/network_security_config"
    }

    signingConfigs {
        if (canSign) create("release") {
            storeFile = rootProject.file(signing.getProperty("storeFile"))
            storePassword = signing.getProperty("storePassword")
            keyAlias = signing.getProperty("keyAlias")
            keyPassword = signing.getProperty("keyPassword")
        }
    }

    buildTypes {
        debug {
            applicationIdSuffix = ".debug"
            versionNameSuffix = "-debug"
        }
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro")
            if (canSign) signingConfig = signingConfigs.getByName("release")
        }
    }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    buildFeatures {
        compose = true
        buildConfig = true
    }
}

kotlin {
    compilerOptions {
        jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17)
    }
}

dependencies {
    implementation(libs.androidx.core.ktx)
    implementation(libs.androidx.activity.compose)
    implementation(platform(libs.androidx.compose.bom))
    implementation(libs.androidx.compose.ui)
    implementation(libs.androidx.compose.ui.graphics)
    implementation(libs.androidx.compose.ui.tooling.preview)
    implementation(libs.androidx.compose.foundation)
    implementation(libs.androidx.compose.material3)
    implementation(libs.androidx.compose.material.icons)
    implementation(libs.androidx.lifecycle.viewmodel.compose)
    implementation(libs.androidx.lifecycle.runtime.compose)
    implementation(libs.okhttp)
    implementation(libs.kotlinx.serialization.json)
    implementation(libs.kotlinx.coroutines.android)
    debugImplementation(libs.androidx.compose.ui.tooling)
    testImplementation(libs.junit)
}
