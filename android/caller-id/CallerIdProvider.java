package dev.clawcall.usbsms;

import android.Manifest;
import android.content.ContentProvider;
import android.content.ContentValues;
import android.content.Context;
import android.content.pm.PackageManager;
import android.database.Cursor;
import android.net.Uri;
import android.os.Binder;
import android.os.Bundle;
import android.util.Base64;
import java.nio.charset.StandardCharsets;
import org.json.JSONException;
import org.json.JSONObject;

public final class CallerIdProvider extends ContentProvider {
    @Override public boolean onCreate() { return true; }

    @Override public Bundle call(String method, String argument, Bundle extras) {
        Context context = getContext();
        context.enforceCallingPermission("android.permission.DUMP", "Caller ID requires ADB shell access");
        int uid = Binder.getCallingUid();
        if (uid != 2000 && uid != 0) {
            throw new SecurityException("Caller ID requires the authorized ADB shell");
        }
        long identity = Binder.clearCallingIdentity();
        try {
            JSONObject result = new JSONObject();
            switch (method) {
                case "status":
                    result.put("phone", granted(context, Manifest.permission.READ_PHONE_STATE));
                    result.put("call_log", granted(context, Manifest.permission.READ_CALL_LOG));
                    result.put("sms", granted(context, Manifest.permission.SEND_SMS)
                            && granted(context, Manifest.permission.RECEIVE_SMS)
                            && granted(context, Manifest.permission.READ_SMS));
                    break;
                case "caller_id":
                    result.put("number", IncomingCaller.takeNumber(context));
                    break;
                default:
                    throw new IllegalArgumentException("Unknown caller ID operation");
            }
            Bundle bundle = new Bundle();
            bundle.putString("payload", Base64.encodeToString(
                    result.toString().getBytes(StandardCharsets.UTF_8),
                    Base64.URL_SAFE | Base64.NO_WRAP | Base64.NO_PADDING));
            return bundle;
        } catch (JSONException error) {
            throw new IllegalStateException("Could not encode caller ID response", error);
        } finally {
            Binder.restoreCallingIdentity(identity);
        }
    }

    private static boolean granted(Context context, String permission) {
        return context.checkSelfPermission(permission) == PackageManager.PERMISSION_GRANTED;
    }

    @Override public String getType(Uri uri) { return null; }
    @Override public Cursor query(Uri uri, String[] projection, String selection, String[] args, String sort) { throw new UnsupportedOperationException(); }
    @Override public Uri insert(Uri uri, ContentValues values) { throw new UnsupportedOperationException(); }
    @Override public int update(Uri uri, ContentValues values, String selection, String[] args) { throw new UnsupportedOperationException(); }
    @Override public int delete(Uri uri, String selection, String[] args) { throw new UnsupportedOperationException(); }
}
