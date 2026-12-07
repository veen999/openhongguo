#!/bin/bash
exec > ~/workspace/toolchain-dl/aar2.log 2>&1
set -xe
export PATH=~/workspace/toolchain/go1.26.0/bin:~/workspace/toolchain/gopath/bin:$PATH
export GOPATH=~/workspace/toolchain/gopath GOCACHE=~/workspace/toolchain/gocache GOMODCACHE=~/workspace/toolchain/gopath/pkg/mod
export JAVA_HOME=~/workspace/toolchain/jdk17; export PATH=$JAVA_HOME/bin:$PATH
export LANG=C.UTF-8 LC_ALL=C.UTF-8 JAVA_TOOL_OPTIONS="-Dfile.encoding=UTF-8 -Djava.net.preferIPv4Stack=true -Djavax.net.ssl.trustStore=$HOME/workspace/toolchain/hatch-truststore.jks -Djavax.net.ssl.trustStorePassword=changeit"
export ANDROID_HOME=~/workspace/android-sdk ANDROID_SDK_ROOT=~/workspace/android-sdk ANDROID_NDK_HOME=~/workspace/android-sdk/ndk
# 2026-12-07：与 ns-gradle.sh 共用 gradle-home-ns（缓存热）；
# preferIPv4Stack 修了默认 home 下守护进程连不上的问题；
# 先 --stop 释放上个构建的守护进程占的 journal 锁，否则新
# 构建会 Timeout waiting to lock journal cache。两个版本都要
# 停：9.3.1 的 --stop 看不到 8.14.3 的守护进程（2026-12-07
# 实测：App 构建留下的 8.14.3 守护进程锁死，9.3.1 --stop
# 却报 No daemons are running）。
export GRADLE_USER_HOME=$HOME/workspace/toolchain/gradle-home-ns
H=~/workspace/hongguo-sdk-fork/bindings/mobile
rm -rf $H/build; mkdir -p $H/build/android
(cd $H/core && gomobile bind -target android -androidapi 21 -javapkg dev.openhongguo -trimpath -ldflags="-s -w" -o $H/build/android/core.aar .)
(cd $H/build/android && unzip -q core.aar classes.jar 'jni/*' && mv classes.jar core.jar)
rm -rf $H/android/libs/core.jar $H/android/src/main/jniLibs; mkdir -p $H/android/libs $H/android/src/main/jniLibs
cp $H/build/android/core.jar $H/android/libs/core.jar
cp -R $H/build/android/jni/. $H/android/src/main/jniLibs/
(cd $H/android && ~/workspace/toolchain/gradle-9.3.1/bin/gradle --stop || true && ~/workspace/toolchain/gradle-8.14.3/bin/gradle --stop || true && ~/workspace/toolchain/gradle-9.3.1/bin/gradle --quiet test assembleRelease)
ls -lh $H/android/build/outputs/aar/
echo AAR2_DONE
