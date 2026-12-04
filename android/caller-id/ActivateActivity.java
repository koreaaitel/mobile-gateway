package dev.clawcall.usbsms;

import android.app.Activity;
import android.os.Bundle;

/** An explicit first launch enables protected phone-state broadcasts on a new install. */
public final class ActivateActivity extends Activity {
    @Override protected void onCreate(Bundle state) {
        super.onCreate(state);
        finish();
    }
}
