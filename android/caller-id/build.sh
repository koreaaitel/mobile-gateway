#!/bin/sh
set -eu

driver=$1
output=$2
version=$3
case "$version" in
    *[!0-9.]*|'') echo "APK version must be numeric (major.minor.patch)" >&2; exit 1 ;;
esac
version_code=$(printf '%s\n' "$version" | awk -F. 'NF == 3 && $1 <= 2000 && $2 < 1000 && $3 < 1000 { print $1*1000000 + $2*1000 + $3 }')
test -n "$version_code"
root=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
scratch=$(mktemp -d)
trap 'rm -r "$scratch"' EXIT
mkdir "$scratch/classes" "$scratch/dex"
platform="$ANDROID_HOME/platforms/android-36/android.jar"
tools="$ANDROID_HOME/build-tools/36.0.0"

# Keep the bundled package independent of the standalone APK installed on the same phone.
sed 's/dev.clawcall.usbsms.pdu/com.koreaaitel.gateway.callerid.pdu/g' \
    "$driver/android-sms/src/dev/clawcall/usbsms/MmsFileProvider.java" > "$scratch/MmsFileProvider.java"
set --
for class in IncomingCaller IncomingSms LmsPdu MmsInbox SentSms SmsStore UsbSmsProvider; do
    set -- "$@" "$driver/android-sms/src/dev/clawcall/usbsms/$class.java"
done
javac --release 11 -classpath "$platform" -d "$scratch/classes" \
    "$@" \
    "$scratch/MmsFileProvider.java" "$root/CallerIdProvider.java" "$root/ActivateActivity.java"
"$tools/d8" --min-api 31 --lib "$platform" --output "$scratch/dex" \
    "$scratch/classes/dev/clawcall/usbsms/"*.class
# The APK has no resources of its own. Link the manifest with the framework
# matching the native aapt, whose resource-table format predates android-36.
aapt package -f -M "$root/AndroidManifest.xml" -I /usr/share/android-framework-res/framework-res.apk \
    --min-sdk-version 31 --target-sdk-version 36 --version-code "$version_code" --version-name "$version" \
    -F "$scratch/unsigned.apk"
(cd "$scratch/dex" && zip -q "$scratch/unsigned.apk" classes.dex)
zipalign -f 4 "$scratch/unsigned.apk" "$scratch/aligned.apk"

keystore=/run/secrets/caller_keystore
password=/run/secrets/caller_password
if [ "${CALLER_RELEASE_SIGNING:-no}" = yes ]; then
    test -s "$keystore" && test -s "$password"
else
    keystore="$scratch/local-debug.p12"
    password="$scratch/password"
    printf '%s\n' android > "$password"
    keytool -genkeypair -noprompt -alias caller-id -keyalg RSA -keysize 2048 -validity 3650 \
        -dname "CN=Local Mobile Gateway test" -keystore "$keystore" -storepass:file "$password"
fi
"$tools/apksigner" sign --ks "$keystore" --ks-key-alias caller-id --ks-pass "file:$password" \
    --out "$output" "$scratch/aligned.apk"
"$tools/apksigner" verify --min-sdk-version 31 "$output"
