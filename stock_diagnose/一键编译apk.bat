@echo off
rem Build A-share diagnose apk (mirrors + toolchain configured)
set PUB_HOSTED_URL=https://pub.flutter-io.cn
set FLUTTER_STORAGE_BASE_URL=https://storage.flutter-io.cn
set JAVA_HOME=E:/dev/jdk17
set ANDROID_HOME=E:/dev/android-sdk
set ANDROID_SDK_ROOT=E:/dev/android-sdk
set PATH=E:/dev/flutter/bin;%PATH%
cd /d "%~dp0"
echo Building release apk (first build may be slow)...
flutter build apk --release
echo.
echo ============================================
echo Build done! apk location:
echo build\app\outputs\flutter-apk\app-release.apk
echo ============================================
pause
